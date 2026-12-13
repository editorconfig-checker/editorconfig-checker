package utils

import (
	"testing"
)

func TestGetEolChar(t *testing.T) {
	getEolCharTests := []struct {
		input    string
		expected string
	}{
		{"lf", "\n"},
		{"cr", "\r"},
		{"crlf", "\r\n"},
		{"", "\n"},
	}

	for _, tt := range getEolCharTests {
		actual := GetEolChar(tt.input)
		if actual != tt.expected {
			t.Errorf("GetEolChar(%s): expected: %v, got: %v", tt.input, tt.expected, actual)
		}
	}
}

func TestIsRegularFile(t *testing.T) {
	isRegularFileTests := []struct {
		input    string
		expected bool
	}{
		{"./utils.go", true},
		{"./notExisting.go", false},
		{".", false},
	}

	for _, tt := range isRegularFileTests {
		actual := IsRegularFile(tt.input)
		if actual != tt.expected {
			t.Errorf("IsRegularFile(%s): expected: %v, got: %v", tt.input, tt.expected, actual)
		}
	}
}

func TestIsDirectory(t *testing.T) {
	isDirectoryTests := []struct {
		input    string
		expected bool
	}{
		{".", true},
		{"./notExisting", false},
		{"./utils.go", false},
	}

	for _, tt := range isDirectoryTests {
		actual := IsDirectory(tt.input)
		if actual != tt.expected {
			t.Errorf("IsDirectory(%s): expected: %v, got: %v", tt.input, tt.expected, actual)
		}
	}
}

func TestFileExists(t *testing.T) {
	fileExistsTests := []struct {
		input    string
		expected bool
	}{
		{"./utils.go", true},
		{"./notExisting.go", false},
	}

	for _, tt := range fileExistsTests {
		actual := FileExists(tt.input)
		if actual != tt.expected {
			t.Errorf("FileExists(%s): expected: %v, got: %v", tt.input, tt.expected, actual)
		}
	}
}

func TestLineBreakLen(t *testing.T) {
	lineBreakLenTests := []struct {
		name      string
		content   string
		index     int
		fileHasLF bool
		expected  int
	}{
		{"negative index", "a\n", -1, true, 0},
		{"index past end", "a\n", 2, true, 0},
		{"lf", "a\n", 1, true, 1},
		{"crlf pair", "a\r\n", 1, true, 2},
		{"embedded cr with lf file", "a\rb\n", 1, true, 0},
		{"trailing cr with lf file", "a\r", 1, true, 1},
		{"cr only file", "a\rb", 1, false, 1},
		{"ordinary byte", "abc", 1, false, 0},
	}

	for _, tt := range lineBreakLenTests {
		t.Run(tt.name, func(t *testing.T) {
			actual := LineBreakLen([]byte(tt.content), tt.index, tt.fileHasLF)
			if actual != tt.expected {
				t.Errorf(
					"LineBreakLen(%q, %d, %v): expected: %d, got: %d",
					tt.content,
					tt.index,
					tt.fileHasLF,
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestFileHasLF(t *testing.T) {
	fileHasLFTests := []struct {
		content  string
		expected bool
	}{
		{"a\nb", true},
		{"a\rb", false},
		{"", false},
	}

	for _, tt := range fileHasLFTests {
		actual := FileHasLF([]byte(tt.content))
		if actual != tt.expected {
			t.Errorf("FileHasLF(%q): expected: %v, got: %v", tt.content, tt.expected, actual)
		}
	}
}
