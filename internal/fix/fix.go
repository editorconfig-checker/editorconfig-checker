// Package fix provides safe fixes for a subset of EditorConfig rules.
package fix

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	editorconfig "github.com/editorconfig/editorconfig-core-go/v2"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/encoding"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/utils"
	// x-release-please-end
)

// File applies the safe, supported fixes for filePath. It returns true when
// the file was changed. Rules which are not explicitly supported remain check-only.
// Files which are not valid UTF-8 (including binary-like files) are deliberately
// not modified: rewriting those files without an encoding-aware encoder could
// corrupt their contents.
func File(filePath string, cfg config.Config, def *editorconfig.Definition) (bool, error) {
	info, content, ok, err := readFixableFile(filePath, cfg, def)
	if err != nil || !ok {
		return false, err
	}
	fixed, changed := fixContent(content, cfg, def)
	if !changed {
		return false, nil
	}
	if err := atomicWrite(filePath, fixed, fileMode(info), info); err != nil {
		return false, err
	}
	return true, nil
}

func readFixableFile(filePath string, cfg config.Config, def *editorconfig.Definition) (os.FileInfo, []byte, bool, error) {
	info, err := os.Lstat(filePath)
	if err != nil {
		return nil, nil, false, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		verbose(&cfg, "Skipping %s: symbolic links are not modified", filePath)
		return info, nil, false, nil
	}
	if !info.Mode().IsRegular() {
		verbose(&cfg, "Skipping %s: not a regular file", filePath)
		return info, nil, false, nil
	}
	content, err := os.ReadFile(filePath)
	if err != nil {
		return info, nil, false, err
	}
	// Empty files are intentionally left alone. The validation pipeline treats
	// them as having no lines, regardless of insert_final_newline.
	if len(content) == 0 {
		return info, nil, false, nil
	}
	if bytes.Contains(content, []byte("\x00")) {
		verbose(&cfg, "Skipping %s: binary-like content", filePath)
		return info, nil, false, nil
	}
	if hasDisableFile(content, loneCRIsContent(content, def)) {
		return info, nil, false, nil
	}
	if !utf8.Valid(content) {
		verbose(&cfg, "Skipping %s: content is not valid UTF-8", filePath)
		return info, nil, false, nil
	}
	encodingName, _, _ := encoding.Detect(content)
	if !isSupportedEncoding(encodingName) {
		verbose(&cfg, "Skipping %s: unsupported encoding %s", filePath, encodingName)
		return info, nil, false, nil
	}
	return info, content, true, nil
}

func isSupportedEncoding(name string) bool {
	normalized := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(name))
	return normalized == "" || normalized == "unknown" || normalized == "ascii" ||
		normalized == "utf8" || normalized == "utf8sig" || normalized == "utf8bom"
}

func fixContent(original []byte, cfg config.Config, def *editorconfig.Definition) ([]byte, bool) {
	bom := []byte(nil)
	content := original
	if bytes.HasPrefix(content, []byte{0xef, 0xbb, 0xbf}) {
		bom, content = append([]byte(nil), content[:3]...), content[3:]
	}

	desiredEOL, valid := configuredEOL(def.Raw["end_of_line"])
	if !valid {
		// Unknown values are reported by validation; never guess a rewrite.
		return original, false
	}
	insert, valid := configuredFinalNewline(def.Raw["insert_final_newline"])
	if !valid {
		return original, false
	}
	trim := strings.ToLower(def.Raw["trim_trailing_whitespace"]) == "true" && !cfg.Disable.TrimTrailingWhitespace
	if cfg.Disable.EndOfLine {
		desiredEOL = ""
	}
	if cfg.Disable.InsertFinalNewline {
		insert = ""
	}
	desiredBOM, bomConfigured := configuredBOM(def.Raw["charset"])
	if cfg.Disable.Charset {
		bomConfigured = false
	}
	if !trim && desiredEOL == "" && insert == "" && !bomConfigured {
		return original, false
	}

	fixed := fixLines(splitLines(content, loneCRIsContent(content, def)), trim, desiredEOL)
	fixed = fixFinalNewline(fixed, insert, desiredEOL)
	switch {
	case bomConfigured && desiredBOM && bom == nil:
		// charset = utf-8-bom on a file without a BOM adds it.
		fixed = append([]byte{0xef, 0xbb, 0xbf}, fixed...)
	case bomConfigured && !desiredBOM:
		// charset = utf-8 removes the BOM; the content was already split off.
	default:
		// No charset decision keeps the file's BOM state as-is.
		fixed = append(bom, fixed...)
	}
	return fixed, !bytes.Equal(original, fixed)
}

// configuredBOM maps a charset EditorConfig value to the BOM state a fixed
// file should have. Only the UTF-8 variants carry a BOM decision: other
// charsets are not fixable here (their files never reach the fixer as valid
// UTF-8), and validation reports unknown values itself. The second return is
// false when no decision can be made and the current BOM state must be kept.
func configuredBOM(raw string) (bool, bool) {
	normalized := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(strings.TrimSpace(raw)))
	switch normalized {
	case "", "unset", "latin1", "unknown":
		return false, false
	case "utf8":
		return false, true
	case "utf8bom", "utf8sig":
		return true, true
	default:
		return false, false
	}
}

func configuredEOL(raw string) (string, bool) {
	switch value := strings.ToLower(raw); value {
	case "", "unset":
		return "", true
	case "lf":
		return "\n", true
	case "cr":
		return "\r", true
	case "crlf":
		return "\r\n", true
	default:
		return "", false
	}
}

func configuredFinalNewline(raw string) (string, bool) {
	switch value := strings.ToLower(raw); value {
	case "", "unset":
		return "", true
	case "true", "false":
		return value, true
	default:
		return "", false
	}
}

func fixLines(parts []linePart, trim bool, desiredEOL string) []byte {
	var out bytes.Buffer
	for _, part := range parts {
		line := part.text
		terminator := part.terminator
		if desiredEOL != "" && len(terminator) != 0 {
			terminator = []byte(desiredEOL)
		}
		cutset := ""
		if trim && !part.disabled {
			cutset = " \t"
		}
		// A CR left at the end of the line would not stay content: together
		// with the LF written after it, it reads as a CRLF, and as the last
		// byte of the file it is a line break of its own.
		if len(terminator) == 0 || terminator[0] == '\n' {
			cutset += "\r"
		}
		line = bytes.TrimRight(line, cutset)
		out.Write(line)
		out.Write(terminator)
	}
	return out.Bytes()
}

func fixFinalNewline(content []byte, insert, desiredEOL string) []byte {
	if insert == "true" {
		eol := desiredEOL
		if eol == "" {
			eol = detectFinalEOL(content)
			if eol == "" {
				eol = "\n"
			}
		}
		if !bytes.HasSuffix(content, []byte(eol)) {
			content = append(content, eol...)
		}
	} else if insert == "false" {
		for len(content) > 0 {
			if bytes.HasSuffix(content, []byte("\r\n")) {
				content = content[:len(content)-2]
			} else if content[len(content)-1] == '\r' || content[len(content)-1] == '\n' {
				content = content[:len(content)-1]
			} else {
				break
			}
		}
	}
	return content
}

func verbose(cfg *config.Config, format string, args ...any) {
	if cfg.Logger != nil {
		cfg.Logger.Verbose(format, args...)
	}
}

// atomicWrite writes in the target directory and then renames the complete
// file into place. This is crash-resistant and atomic on platforms/filesystems
// where os.Rename provides those guarantees (Go documents that non-Unix
// replacement is not atomic). It retains supported permission bits. The temp
// file is always cleaned up on failure. Symlinks are rejected by FixFile before
// this function is called. Replacing a path does not update other hard links.
func atomicWrite(path string, content []byte, mode os.FileMode, original os.FileInfo) (err error) {
	dir, base := splitPath(path)
	tmp, err := os.CreateTemp(dir, "."+base+".editorconfig-checker-*")
	if err != nil {
		return fmt.Errorf("create temporary file for %s: %w", path, err)
	}
	tmpName := tmp.Name()
	defer func() {
		if removeErr := os.Remove(tmpName); err == nil && removeErr != nil && !os.IsNotExist(removeErr) {
			err = fmt.Errorf("remove temporary file %s: %w", tmpName, removeErr)
		}
	}()
	if _, err = tmp.Write(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temporary file for %s: %w", path, err)
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temporary file for %s: %w", path, err)
	}
	// Set permissions after writing because Unix clears setuid/setgid bits
	// when a file's contents are modified.
	if err = tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set permissions on temporary file for %s: %w", path, err)
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temporary file metadata for %s: %w", path, err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temporary file for %s: %w", path, err)
	}
	current, statErr := os.Lstat(path)
	if statErr != nil {
		return fmt.Errorf("check %s before replacement: %w", path, statErr)
	}
	if !current.Mode().IsRegular() || !os.SameFile(original, current) || current.Size() != original.Size() || !current.ModTime().Equal(original.ModTime()) {
		return fmt.Errorf("refusing to replace %s: file changed while it was being fixed", path)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}

func fileMode(info os.FileInfo) os.FileMode {
	return info.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky)
}

func splitPath(path string) (string, string) {
	return filepath.Dir(path), filepath.Base(path)
}

type linePart struct {
	text, terminator []byte
	disabled         bool
}

// loneCRIsContent reports whether a CR that is not part of a CRLF belongs to the
// line it is in, see utils.LineBreakLen. With end_of_line = cr it always ends the
// line, also in a file that still has an LF somewhere: the check reads the file
// the same way, see files.ReadLines.
func loneCRIsContent(content []byte, def *editorconfig.Definition) bool {
	return strings.ToLower(def.Raw["end_of_line"]) != "cr" && utils.FileHasLF(content)
}

func splitLines(content []byte, crIsContent bool) []linePart {
	var result []linePart
	start := 0
	for i := 0; i < len(content); {
		n := utils.LineBreakLen(content, i, crIsContent)
		if n == 0 {
			i++
			continue
		}
		result = append(result, linePart{
			text:       append([]byte(nil), content[start:i]...),
			terminator: append([]byte(nil), content[i:i+n]...),
		})
		i += n
		start = i
	}
	if start < len(content) {
		result = append(result, linePart{text: append([]byte(nil), content[start:]...)})
	}
	// Match the line-scoped directives understood by validation. Global rules
	// (line endings and final newlines) are intentionally not line-scoped, but
	// trailing whitespace is.
	const (
		disable              = "editorconfig-checker-disable"
		disableLine          = "editorconfig-checker-disable-line"
		disableNextDirective = "editorconfig-checker-disable-next-line"
		enable               = "editorconfig-checker-enable"
	)
	disabled, disableNext := false, false
	for i := range result {
		line := string(result[i].text)
		if disabled && strings.Contains(line, enable) {
			disabled = false
		}
		result[i].disabled = disabled || disableNext
		if disableNext {
			disableNext = false
		}
		idx := strings.Index(line, disable)
		if idx < 0 {
			continue
		}
		directive := line[idx:]
		if strings.Contains(directive, disableNextDirective) {
			disableNext = true
		}
		if strings.Contains(directive, disableLine) {
			result[i].disabled = true
		}
		if !strings.Contains(directive, disableNextDirective) && !strings.Contains(directive, disableLine) {
			disabled = true
			// A block-disable directive is itself skipped by validation.
			result[i].disabled = true
		}
	}
	return result
}

// detectFinalEOL returns the line terminator that ends the last complete line
// of content, or "" when content holds no line terminator at all. It looks for
// the last terminator anywhere in content rather than only at the suffix,
// because the caller needs an answer precisely when content does *not* end
// with a terminator; a suffix-only check returns "" in exactly that case and
// leaves the caller guessing. A CR that is line content is not a terminator.
func detectFinalEOL(content []byte) string {
	idx := bytes.LastIndexAny(content, "\r\n")
	if idx < 0 {
		return ""
	}
	if utils.LineBreakLen(content, idx, utils.FileHasLF(content)) == 0 {
		idx = bytes.LastIndexByte(content, '\n')
	}
	if content[idx] == '\r' {
		return "\r"
	}
	if idx > 0 && content[idx-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

func hasDisableFile(content []byte, crIsContent bool) bool {
	first := content
	for i := 0; i < len(content); {
		n := utils.LineBreakLen(content, i, crIsContent)
		if n > 0 {
			first = content[:i]
			break
		}
		i++
	}
	return bytes.Contains(first, []byte("editorconfig-checker-disable-file"))
}
