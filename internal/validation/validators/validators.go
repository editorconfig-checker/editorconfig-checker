// Package validators provides functions to validate if the rules of the `.editorconfig` are respected
package validators

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/encoding"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/utils"
	// x-release-please-end
)

var (
	spaceRegexp              = regexp.MustCompile(`^( )*([^ \t]|$)`)
	tabRegexp                = regexp.MustCompile("^(\t)*( \\* ?|[^ \t]|$)")
	spacesAfterTabsRegexp    = regexp.MustCompile("(^(\t)*\\S)|(^(\t)+( )*\\S)|(^ \\S)")
	trailingWhitespaceRegexp = regexp.MustCompile("^.*[ \t]+$")
	finalNewlineRegexp       = regexp.MustCompile("(\n|\r|\r\n)$")
)

// Indentation validates a files indentation
func Indentation(line string, indentStyle string, indentSize int, config config.Config) error {
	switch indentStyle {
	case "space":
		return Space(line, indentSize, config)
	case "tab":
		return Tab(line, config)
	default:
		// if no indentStyle is given it should be valid
		return nil
	}
}

// indentSizeRegexps holds the compiled indent size pattern of Space for each indent size.
// Space runs for every line, and compiling the pattern again for each line cost
// more than matching it.
var indentSizeRegexps sync.Map // int -> *regexp.Regexp

// indentSizeRegexp returns the compiled indent size pattern for indentSize, or nil
// if it does not compile (an indent size above the regexp repeat limit of 1000).
func indentSizeRegexp(indentSize int) *regexp.Regexp {
	if re, ok := indentSizeRegexps.Load(indentSize); ok {
		return re.(*regexp.Regexp)
	}

	// match recurring spaces indentSize times - this can be recurring or never
	// match either a space followed by a * and maybe a space (block-comments)
	// or match everything despite a space or tab-character
	// re is nil when the pattern does not compile; Space then reports the line as before.
	re, _ := regexp.Compile(fmt.Sprintf("^( {%d})*( \\* ?|[^ \t]|$)", indentSize))
	indentSizeRegexps.Store(indentSize, re)

	return re
}

// Space validates if a line is indented correctly respecting the indentSize
func Space(line string, indentSize int, config config.Config) error {
	if len(line) > 0 {
		// match recurring spaces and everything except tab characters
		matched := spaceRegexp.MatchString(line)

		if !matched {
			return fmt.Errorf("wrong indent style found (tabs instead of spaces)")
		}

		if !config.Disable.IndentSize && indentSize > 0 {
			re := indentSizeRegexp(indentSize)

			if re == nil || !re.MatchString(line) {
				return fmt.Errorf("wrong number of left-padding spaces(want multiple of %d)", indentSize)
			}
		}
	}

	return nil
}

// Tab validates if a line is indented with only tabs
func Tab(line string, config config.Config) error {
	if len(line) > 0 {
		// match starting with one or more tabs followed by a non-whitespace char
		// OR
		// match starting with one or more tabs, followed by one space and followed by at least one non-whitespace character
		// OR
		// match starting with a space followed by at least one non-whitespace character

		re := tabRegexp

		if config.SpacesAfterTabs {
			re = spacesAfterTabsRegexp
		}

		matched := re.MatchString(line)

		if !matched {
			return errors.New("wrong indentation type (spaces instead of tabs)")
		}

	}

	return nil
}

// TrailingWhitespace validates if a line has trailing whitespace
func TrailingWhitespace(line string, trimTrailingWhitespace bool) error {
	if trimTrailingWhitespace {
		matched := trailingWhitespaceRegexp.MatchString(line)

		if matched {
			return errors.New("trailing whitespace")
		}
	}

	return nil
}

// FinalNewline validates if a file has a final and correct newline
func FinalNewline(fileContent string, insertFinalNewline string, endOfLine string) error {
	if endOfLine != "" && endOfLine != "unset" && insertFinalNewline == "true" {
		expectedEolChar := utils.GetEolChar(endOfLine)
		if !strings.HasSuffix(fileContent, expectedEolChar) || (expectedEolChar == "\n" && strings.HasSuffix(fileContent, "\r\n")) {
			return errors.New("wrong line endings or no final newline")
		}
	} else {
		hasFinalNewline := finalNewlineRegexp.MatchString(fileContent)

		if insertFinalNewline == "false" && hasFinalNewline {
			return errors.New("no final newline expected")
		}

		if insertFinalNewline == "true" && !hasFinalNewline {
			return errors.New("final newline expected")
		}
	}

	return nil
}

// LineEnding validates if a file uses the correct line endings.
// A carriage return that sits inside an LF-terminated line is content. Vim
// patterns such as :%s/^M$// store that byte in the line, and it is not a break.
func LineEnding(fileContent string, endOfLine string) error {
	if endOfLine == "" || endOfLine == "unset" {
		return nil
	}
	var expected string
	switch endOfLine {
	case "lf":
		expected = "\n"
	case "cr":
		expected = "\r"
	case "crlf":
		expected = "\r\n"
	default:
		return nil
	}

	content := []byte(fileContent)
	hasLF := utils.FileHasLF(content)
	for i := 0; i < len(content); {
		n := utils.LineBreakLen(content, i, hasLF)
		if n == 0 {
			i++
			continue
		}
		if string(content[i:i+n]) != expected {
			return errors.New("not all lines have the correct end of line character")
		}
		i += n
	}

	return nil
}

func MaxLineLength(line string, maxLineLength int, charSet string) error {
	var length int
	if charSet == "utf-8" || charSet == "utf-8-bom" {
		if charSet == "utf-8-bom" && strings.HasPrefix(line, "\xEF\xBB\xBF") {
			line = line[3:] // strip BOM
		}
		length = utf8.RuneCountInString(line)
	} else {
		// TODO: Handle utf-16be and utf-16le properly. Unfortunately, Go doesn't provide a utf16.RuneCountinString() function
		// Just go with byte count
		length = len(line)
	}

	if length > maxLineLength {
		return fmt.Errorf("line too long (%d instead of %d)", length, maxLineLength)
	}

	return nil
}

// Charset validates a file's charset
func Charset(charsetWanted string, charsetFound string) error {
	if charsetWanted == "unset" {
		return nil
	}
	if charsetFound == encoding.UnknownEncoding {
		return nil
	}
	if !encoding.CharsetsMatch(charsetFound, charsetWanted) {
		// lowercase it as that's how they're listed in the ec spec.
		charsetWanted = strings.ToLower(charsetWanted)
		return fmt.Errorf("wrong character encoding (%q instead of %q)", charsetFound, charsetWanted)
	}
	return nil
}
