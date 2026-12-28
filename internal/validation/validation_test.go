package validation

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	// x-release-please-end

	"github.com/editorconfig/editorconfig-core-go/v2"
)

func TestProcessValidation(t *testing.T) {
	configuration := config.NewConfig(nil)
	configuration.Verbose = true

	processValidationResult := ProcessValidation([]string{"./../../cmd/editorconfig-checker/main.go"}, *configuration)
	if len(processValidationResult) > 1 || len(processValidationResult[0].Errors) != 0 {
		t.Error("Should not have errors when validating main.go, got", processValidationResult)
	}

	processValidationResult = ProcessValidation([]string{"./../../testfiles/disabled-file.ext"}, *configuration)
	if len(processValidationResult) > 1 || len(processValidationResult[0].Errors) != 0 {
		t.Error("Disabled file should have no errors, got", processValidationResult)
	}

	processValidationResult = ProcessValidation([]string{"./../../testfiles/empty-file.txt"}, *configuration)
	if len(processValidationResult) > 1 || len(processValidationResult[0].Errors) != 0 {
		t.Error("Empty file should have no errors, got", processValidationResult)
	}

	processValidationResult = ProcessValidation([]string{"./../../testfiles/wrong-file.txt"}, *configuration)
	if (len(processValidationResult) > 1) || (len(processValidationResult[0].Errors) != 1) {
		t.Error("Wrong file should have errors, got", processValidationResult)
	}

	processValidationResult = ProcessValidation([]string{"./../../testfiles/definitely-not-utf8.txt"}, *configuration)
	if (len(processValidationResult) > 1) || (len(processValidationResult[0].Errors) != 1) {
		t.Error("definitely-not-utf8 file should have errors, got", processValidationResult)
	}
}

func TestValidateFile(t *testing.T) {
	configuration := config.NewConfig(nil)
	configuration.Verbose = true

	result := ValidateFile("./../../cmd/editorconfig-checker/main.go", *configuration)
	if len(result) != 0 {
		t.Error("Should not have errors when validating main.go, got", result)
	}

	result = ValidateFile("./../../testfiles/wrong-file.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have errors when validating file with one error, got", result)
	}

	configuration.Disable.Indentation = true
	result = ValidateFile("./../../testfiles/wrong-file.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.SpacesAfterTabs = true
	result = ValidateFile("./../../testfiles/spaces-after-tabs.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors when validating valid file, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.SpacesAfterTabs = false
	result = ValidateFile("./../../testfiles/zero-indent.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors when validating valid file, got", result)
	}

	result = ValidateFile("./../../testfiles/disabled-line.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors when validating valid file, got", result)
	}

	result = ValidateFile("./../../testfiles/disabled-next-line.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors when validating valid file, got", result)
	}

	result = ValidateFile("./../../testfiles/disabled-block.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors when validating valid file, got", result)
	}

	result = ValidateFile("./../../testfiles/disabled-block-with-error.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.SpacesAfterTabs = false
	result = ValidateFile("./../../testfiles/spaces-after-tabs.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/trailing-whitespace.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	configuration.Disable.TrimTrailingWhitespace = true
	result = ValidateFile("./../../testfiles/trailing-whitespace.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/final-newline-missing.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	configuration.Disable.InsertFinalNewline = true
	result = ValidateFile("./../../testfiles/final-newline-missing.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/wrong-line-ending.txt", *configuration)
	if len(result) == 0 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/wrong-next-line.txt", *configuration)
	nbExpectedError := 2
	if len(result) != nbExpectedError {
		t.Errorf("Should have %d error, got %v", nbExpectedError, result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	configuration.Disable.EndOfLine = true
	configuration.Disable.InsertFinalNewline = true
	result = ValidateFile("./../../testfiles/wrong-line-ending.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/line-to-long.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	configuration.Disable.MaxLineLength = true
	result = ValidateFile("./../../testfiles/line-to-long.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/invalid-max-line-length.txt", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error for an unparsable max_line_length, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	result = ValidateFile("./../../testfiles/spaces-with-tab.c", *configuration)
	if len(result) != 1 {
		t.Error("Should have one error, got", result)
	}

	configuration = config.NewConfig(nil)
	configuration.Verbose = true
	configuration.Disable.Indentation = true
	result = ValidateFile("./../../testfiles/favorites.gpx.txt", *configuration)
	if len(result) != 0 {
		t.Error("Should have no errors when validating valid file, got", result)
	}
}

func TestValidateFileWithDefinitionCarriageReturnLineEndings(t *testing.T) {
	definition := func(endOfLine string) *editorconfig.Definition {
		return &editorconfig.Definition{Raw: map[string]string{
			"end_of_line":              endOfLine,
			"indent_style":             "space",
			"indent_size":              "4",
			"trim_trailing_whitespace": "true",
			"max_line_length":          "60",
		}}
	}

	tests := []struct {
		name      string
		content   string
		endOfLine string
		lines     []int
	}{
		{
			// every line is checked on its own, as in a file with LF line endings
			name:      "cr",
			content:   "first\r\tindented with a tab\rtrailing space \r   three spaces\rthis line is longer than the sixty characters that are allowed here\r",
			endOfLine: "cr",
			lines:     []int{2, 3, 4, 5},
		},
		{
			name:      "cr, uppercase value",
			content:   "first\r\tindented with a tab\rtrailing space \r   three spaces\rthis line is longer than the sixty characters that are allowed here\r",
			endOfLine: "CR",
			lines:     []int{2, 3, 4, 5},
		},
		{
			name:      "lf",
			content:   "first\n\tindented with a tab\ntrailing space \n   three spaces\nthis line is longer than the sixty characters that are allowed here\n",
			endOfLine: "lf",
			lines:     []int{2, 3, 4, 5},
		},
		{
			// a directive only affects the lines it is meant for
			name:      "cr, disable-line",
			content:   "first\rtrailing space \rtrailing space // editorconfig-checker-disable-line \rtrailing space \r",
			endOfLine: "cr",
			lines:     []int{2, 4},
		},
		{
			name:      "cr, disable-next-line",
			content:   "// editorconfig-checker-disable-next-line\rtrailing space \rtrailing space \r",
			endOfLine: "cr",
			lines:     []int{3},
		},
		{
			name:      "cr, disable and enable",
			content:   "space \r// editorconfig-checker-disable\rspace \r// editorconfig-checker-enable\rspace \r",
			endOfLine: "cr",
			lines:     []int{1, 5},
		},
		{
			// only on the first line does disable-file turn the checks off
			name:      "cr, disable-file on the second line",
			content:   "trailing space \r// editorconfig-checker-disable-file\r",
			endOfLine: "cr",
			lines:     []int{1},
		},
		{
			name:      "cr, disable-file on the first line",
			content:   "// editorconfig-checker-disable-file\rtrailing space \r",
			endOfLine: "cr",
		},
		{
			// a CR inside a line of an LF file is line content, not a line break
			name:      "lf, carriage return inside a line",
			content:   "one\rtwo \n",
			endOfLine: "lf",
			lines:     []int{1},
		},
	}

	for _, test := range tests {
		filePath := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(filePath, []byte(test.content), 0o644); err != nil {
			t.Fatal(err)
		}

		result := ValidateFileWithDefinition(filePath, *config.NewConfig(nil), definition(test.endOfLine))
		var lines []int
		for _, validationError := range result {
			lines = append(lines, validationError.LineNumber)
		}
		if len(lines) != len(test.lines) {
			t.Errorf("%s: want errors on lines %v, got %v", test.name, test.lines, result)
			continue
		}
		for i := range lines {
			if lines[i] != test.lines[i] {
				t.Errorf("%s: want errors on lines %v, got %v", test.name, test.lines, result)
				break
			}
		}
	}
}

func TestValidateFileWithDefinitionDisabledRules(t *testing.T) {
	definition := &editorconfig.Definition{Raw: map[string]string{
		"charset":                  "utf-8-bom",
		"end_of_line":              "lf",
		"indent_style":             "space",
		"indent_size":              "4",
		"insert_final_newline":     "true",
		"trim_trailing_whitespace": "true",
		"max_line_length":          "80",
	}}
	// an indentation of three spaces, trailing whitespace and more than 80 characters
	const line = "   three spaces, a line that is far too long and ends with a space, so it has it all "

	tests := []struct {
		name, content string
		want          []string
	}{
		{
			name:    "one rule in the next line",
			content: "// editorconfig-checker-disable-next-line rule:max-line-length\n" + line + "\n",
			want:    []string{"-1 charset", "2 trailing", "2 indentation"},
		},
		{
			name:    "a block, then everything again",
			content: "// editorconfig-checker-disable rule:indent-size rule:trim-trailing-whitespace\n" + line + "\n// editorconfig-checker-enable\n" + line + "\n",
			want:    []string{"-1 charset", "2 length", "4 trailing", "4 indentation", "4 length"},
		},
		{
			name:    "an unknown rule",
			content: "// editorconfig-checker-" + "disable-next-line rule:max-length\n" + line + "\n",
			want:    []string{"-1 charset", `1 unknown rule "max-length" in an editorconfig-checker comment`, "2 trailing", "2 indentation", "2 length"},
		},
		{
			name:    "rules for the whole file",
			content: "// editorconfig-checker-" + "disable-file rule:charset rule:insert-final-newline\n" + line,
			want:    []string{"2 trailing", "2 indentation", "2 length"},
		},
	}

	kinds := map[string]string{"trailing": "trailing", "wrong number": "indentation", "line too long": "length", "wrong character encoding": "charset"}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filePath := filepath.Join(t.TempDir(), "file.txt")
			if err := os.WriteFile(filePath, []byte(test.content), 0o644); err != nil {
				t.Fatal(err)
			}

			var got []string
			for _, validationError := range ValidateFileWithDefinition(filePath, *config.NewConfig(nil), definition) {
				kind := validationError.Message.Error()
				for prefix, name := range kinds {
					if strings.HasPrefix(kind, prefix) {
						kind = name
					}
				}
				got = append(got, fmt.Sprintf("%d %s", validationError.LineNumber, kind))
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestValidateFileWithDefinitionUppercaseValues(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(filePath, []byte("a\r\n\tb \r\n   c"), 0o644); err != nil {
		t.Fatal(err)
	}

	// the values of the known properties are case-insensitive
	def := &editorconfig.Definition{Raw: map[string]string{
		"end_of_line":              "LF",
		"indent_style":             "Space",
		"indent_size":              "4",
		"insert_final_newline":     "TRUE",
		"trim_trailing_whitespace": "True",
	}}

	result := ValidateFileWithDefinition(filePath, *config.NewConfig(nil), def)
	if len(result) != 5 {
		t.Errorf("Should have 5 errors, got %v", result)
	}
}

func TestValidateFileWithDefinitionMaxLineLengthValues(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(filePath, []byte("first line\nsecond line\nok\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		value   string
		disable bool
		lines   []int
	}{
		// `off` leaves line length to the editor, and `unset` removes the
		// property: neither is checked
		{value: "off"},
		{value: "OFF"},
		{value: "unset"},
		{value: "Unset"},
		{value: "4", lines: []int{1, 2}},
		// an invalid value is reported once for the file, not once per line
		{value: "2px", lines: []int{-1}},
		{value: "2px", disable: true},
	}

	for _, test := range tests {
		configuration := config.NewConfig(nil)
		configuration.Disable.MaxLineLength = test.disable
		def := &editorconfig.Definition{Raw: map[string]string{"max_line_length": test.value}}

		result := ValidateFileWithDefinition(filePath, *configuration, def)
		var lines []int
		for _, validationError := range result {
			lines = append(lines, validationError.LineNumber)
		}
		if !slices.Equal(lines, test.lines) {
			t.Errorf("max_line_length = %s (disabled: %v): want errors on lines %v, got %v", test.value, test.disable, test.lines, result)
		}
	}
}

func TestProcessValidationUnreadableFile(t *testing.T) {
	// a file can be gone or locked by the time it is validated, after it was listed
	filePath := filepath.Join(t.TempDir(), "removed.txt")

	result := ProcessValidation([]string{filePath}, *config.NewConfig(nil))
	if len(result) != 1 || len(result[0].Errors) != 1 || result[0].Errors[0].LineNumber != -1 {
		t.Errorf("Should have one error for the file, got %v", result)
	}
}
