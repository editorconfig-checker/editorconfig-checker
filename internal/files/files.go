// Package files contains functions and structs related to files
package files

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gabriel-vasile/mimetype"

	"github.com/editorconfig/editorconfig-core-go/v2"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/utils"
	// x-release-please-end
)

const DefaultMimeType = "application/octet-stream"

// FileInformation is a Struct which represents some FileInformation
type FileInformation struct {
	Line         string
	Content      string
	FilePath     string
	LineNumber   int
	Editorconfig *editorconfig.Definition
}

// IsExcluded returns whether the file is excluded via arguments or config file
func IsExcluded(filePath string, config config.Config) (bool, error) {
	if len(config.Exclude) == 0 && config.IgnoreDefaults {
		return false, nil
	}

	relativeFilePath, err := GetRelativePath(filePath)
	if err != nil {
		return true, err
	}

	re, err := config.CachedExcludesAsRegexp()
	if err != nil {
		return true, err
	}
	return re.MatchString(relativeFilePath), nil
}

// GetMatchingExclude returns the exclude pattern matching the given file path, if excluded.
func GetMatchingExclude(filePath string, config config.Config) (string, bool, error) {
	isExcluded, err := IsExcluded(filePath, config)
	if err != nil || !isExcluded {
		return "", false, err
	}

	relativeFilePath, _ := GetRelativePath(filePath)

	for _, pattern := range config.GetExcludePatterns() {
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		if re.MatchString(relativeFilePath) {
			return pattern, true, nil
		}
	}

	return "", true, nil
}

// AddToFiles adds a file to a slice if it isn't already in there
// and meets the requirements and returns the new slice.
// A file that does not exist is skipped, any other error is returned.
func AddToFiles(filePaths []string, filePath string, config config.Config) ([]string, error) {
	config.Logger.Debug("AddToFiles: investigating file %s", filePath)

	isExcluded, err := IsExcluded(filePath, config)
	if err == nil && isExcluded {
		config.Logger.Verbose("Not adding %s to be checked, it is excluded", filePath)
		return filePaths, nil
	}

	contentType, err := GetContentType(filePath)
	if err != nil {
		if !isNotExist(err) {
			return filePaths, err
		}
		config.Logger.Error("Could not get the ContentType of file: %s", filePath)
		config.Logger.Error("%s", err)
		return filePaths, nil
	}
	config.Logger.Debug("AddToFiles: detected ContentType %s on file %s", contentType, filePath)

	if !IsAllowedContentType(contentType, config) {
		config.Logger.Verbose("Not adding %s to be checked, it does not have an allowed ContentType", filePath)
		return filePaths, nil
	}

	config.Logger.Verbose("Adding %s to be checked", filePath)
	return append(filePaths, filePath), nil
}

// hasGlobMeta reports whether the path contains any of the glob metacharacters
// recognized by filepath.Match / filepath.Glob: '*', '?', '['.
func hasGlobMeta(path string) bool {
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '*', '?', '[':
			return true
		case '\\':
			if i+1 < len(path) {
				i++
			}
		}
	}
	return false
}

// resolvePassedFile expands a single --passed-file argument into one or more
// concrete paths. Paths that exist on disk are returned unchanged. A path that
// does not exist and holds no glob metacharacters is an error, since the user
// named it explicitly. Patterns are expanded via filepath.Glob; one that
// matches nothing is returned unchanged, so an empty match is not an error.
func resolvePassedFile(passedFile string) ([]string, error) {
	_, statErr := os.Stat(passedFile)
	if statErr == nil {
		return []string{passedFile}, nil
	}
	if !hasGlobMeta(passedFile) {
		// A plain path that is not usable is a user error, not a pattern that
		// matched nothing. Wrap the stat error so a cause other than a missing
		// file, a permission denied on the parent directory for instance, is
		// reported as it is.
		return nil, fmt.Errorf("resolving %s: %w", passedFile, statErr)
	}
	matches, err := filepath.Glob(passedFile)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern %q: %w", passedFile, err)
	}
	if len(matches) == 0 {
		return []string{passedFile}, nil
	}
	return matches, nil
}

// GetFilesFromDirectory returns all files from a directory and its subdirectories which should be checked
func GetFilesFromDirectory(rootDir string, config config.Config) ([]string, error) {
	filePaths := make([]string, 0)
	err := fs.WalkDir(os.DirFS(rootDir), ".", func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		fi, err := de.Info()
		if err != nil {
			return err
		}

		fullPath := filepath.Join(rootDir, path)
		if fi.Mode().IsRegular() {
			filePaths, err = AddToFiles(filePaths, fullPath, config)
			if err != nil {
				return err
			}
		} else if fi.IsDir() {
			if isExcluded, err := IsExcluded(fullPath, config); err == nil && isExcluded {
				config.Logger.Verbose("Not adding %s and subentries to be checked, it is excluded", fullPath)
				return fs.SkipDir
			}
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walking directory %s: %w", rootDir, err)
	}

	return filePaths, nil
}

// GetFiles returns all files which should be checked
func GetFiles(config config.Config) ([]string, error) {
	filePaths := make([]string, 0)

	// Handle explicit passed files
	if len(config.PassedFiles) != 0 {
		seenSkipped := make(map[string]bool)
		for _, passedFile := range config.PassedFiles {
			resolved, err := resolvePassedFile(passedFile)
			if err != nil {
				return filePaths, err
			}
			for _, entry := range resolved {
				if utils.IsDirectory(entry) {
					files, err := GetFilesFromDirectory(entry, config)
					if err != nil {
						return filePaths, err
					}
					filePaths = append(filePaths, files...)
				} else {
					pattern, isExcluded, err := GetMatchingExclude(entry, config)
					if err != nil {
						return filePaths, err
					}
					if isExcluded {
						relPath, relErr := GetRelativePath(entry)
						dedupKey := entry
						if relErr == nil {
							dedupKey = relPath
						}
						if !seenSkipped[dedupKey] {
							seenSkipped[dedupKey] = true
							if config.Logger != nil {
								if pattern != "" {
									config.Logger.Warning("skipped: %s (excluded by pattern %s)", entry, pattern)
								} else {
									config.Logger.Warning("skipped: %s (excluded)", entry)
								}
							}
						}
					} else {
						filePaths, err = AddToFiles(filePaths, entry, config)
						if err != nil {
							return filePaths, err
						}
					}
				}
			}
		}

		return filePaths, nil
	}

	// -z makes git print the paths verbatim and NUL-terminated. Without it, paths
	// with unusual characters (by default any non-ASCII one, see core.quotePath)
	// are printed quoted and escaped, and no such file would be found.
	args := []string{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}
	if config.Changed {
		args = []string{"diff", "--name-only", "-z", "--relative", "--diff-filter=d", "--", "."}
	}
	byteArray, err := exec.Command("git", args...).Output()
	if err != nil {
		if config.Changed {
			// Never expand a failed diff into a full directory walk, especially with --fix.
			return nil, fmt.Errorf("--changed requires a Git working tree: git diff failed: %w", err)
		}
		// It is not a git repository.
		cwd, err := os.Getwd()
		if err != nil {
			return filePaths, err
		}

		return GetFilesFromDirectory(cwd, config)
	}

	filesSlice := strings.SplitSeq(string(byteArray[:]), "\x00")

	var previous string
	for filePath := range filesSlice {
		// A conflicted path can appear twice in a diff (unmerged and modified).
		if config.Changed && filePath == previous {
			continue
		}
		previous = filePath
		if len(filePath) > 0 {
			fi, err := os.Stat(filePath)

			// The err would be a broken symlink for example,
			// so we want to program to continue but the file should not be checked
			if err == nil && fi.Mode().IsRegular() {
				filePaths, err = AddToFiles(filePaths, filePath, config)
				if err != nil {
					return filePaths, err
				}
			}
		}
	}

	return filePaths, nil
}

// ReadLines returns the lines from a file as a slice.
//
// A line ends at an LF or a CRLF. A lone CR ends a line only when endOfLine,
// the end_of_line value of the .editorconfig, is "cr": that is the only case
// in which the file is expected to use it as its line ending. Anywhere else a
// lone CR stays part of the line it is in.
func ReadLines(content string, endOfLine string) []string {
	if endOfLine == "cr" {
		return readLinesWithCR(content)
	}

	var lines []string
	stringReader := strings.NewReader(content)
	fileScanner := bufio.NewScanner(stringReader)
	// By default a line can't be longer than 64 KiB: Scan stops at the first
	// longer line and everything from there on is silently dropped. The
	// content is already in memory, so let a line be as long as all of it.
	fileScanner.Buffer(nil, len(content)+1)
	for fileScanner.Scan() {
		lines = append(lines, fileScanner.Text())
	}

	return lines
}

// readLinesWithCR splits content into lines at every CR, LF or CRLF. Like
// ReadLines it returns no empty last line for content ending in a line ending.
func readLinesWithCR(content string) []string {
	var lines []string
	for len(content) > 0 {
		index := strings.IndexAny(content, "\r\n")
		if index < 0 {
			lines = append(lines, content)
			break
		}

		lines = append(lines, content[:index])
		if strings.HasPrefix(content[index:], "\r\n") {
			index++
		}
		content = content[index+1:]
	}

	return lines
}

// GetContentType returns the content type of a file
func GetContentType(path string) (string, error) {
	fileStat, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	if fileStat.IsDir() {
		return "", fmt.Errorf("%s is a directory", path)
	}

	if fileStat.Size() == 0 {
		return "", nil
	}

	fileContent, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return "", err
	}
	defer fileContent.Close()

	return GetContentTypeBytes(fileContent)
}

// GetContentTypeBytes returns the content type of a byte slice
func GetContentTypeBytes(fileContent io.Reader) (string, error) {
	mimeType, err := mimetype.DetectReader(fileContent)
	if err != nil {
		return "", err
	}

	mime := mimeType.String()
	// Always returns a valid content-type and "application/octet-stream" if no others seemed to match.
	parts := strings.Split(mime, ";")
	if len(parts) > 0 {
		mime = strings.TrimSpace(parts[0])
	}
	if mime == "" {
		return DefaultMimeType, nil
	}
	return mime, nil
}

// PathExists checks whether a path of a file or directory exists or not
func PathExists(filePath string) bool {
	absolutePath, _ := filepath.Abs(filePath)
	_, err := os.Stat(absolutePath)

	return err == nil
}

// GetRelativePath returns the relative path of a file from the current working directory
func GetRelativePath(filePath string) (string, error) {
	filePath = filepath.FromSlash(filePath)
	if !filepath.IsAbs(filePath) {
		// Path is already relative. No changes needed
		return filepath.ToSlash(filePath), nil
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("could not get the current working directory")
	}

	cwd = filepath.FromSlash(cwd)
	rel, err := filepath.Rel(cwd, filePath)
	if err != nil {
		return filepath.ToSlash(filepath.Clean(filePath)), nil
	}

	return filepath.ToSlash(rel), nil
}

// IsAllowedContentType returns whether the contentType is
// an allowed content type to check or not
func IsAllowedContentType(contentType string, config config.Config) bool {
	/*
		why not use mimetype.EqualsAny:
		it would only match types exactly, but we allow our users to give an entire type/ category
	*/
	for _, allowedContentType := range config.AllowedContentTypes {
		if strings.Contains(contentType, allowedContentType) {
			return true
		}
	}

	return false
}
