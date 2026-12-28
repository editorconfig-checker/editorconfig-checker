package directive

import (
	"slices"
	"testing"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	// x-release-please-end
)

func TestScanner(t *testing.T) {
	var (
		none     config.DisabledChecks
		length   = config.DisabledChecks{MaxLineLength: true}
		indent   = config.DisabledChecks{Indentation: true, IndentSize: true}
		trailing = config.DisabledChecks{TrimTrailingWhitespace: true}
	)

	tests := []struct {
		name  string
		lines []string
		want  []config.DisabledChecks
	}{
		{
			name:  "no directive",
			lines: []string{"a", "rule:indentation", "editorconfig-checker"},
			want:  []config.DisabledChecks{none, none, none},
		},
		{
			name:  "a line",
			lines: []string{"a # editorconfig-checker-disable-line rule:indentation", "b"},
			want:  []config.DisabledChecks{indent, none},
		},
		{
			name:  "the next line",
			lines: []string{"# editorconfig-checker-disable-next-line rule:indentation", "a", "b"},
			want:  []config.DisabledChecks{none, indent, none},
		},
		{
			name:  "several rules, then a reason",
			lines: []string{"# editorconfig-checker-disable-line rule:indentation rule:max-line-length, rule:trim-trailing-whitespace see rule:x"},
			want:  []config.DisabledChecks{indent.With(length).With(trailing)},
		},
		{
			name:  "only the size of the indentation",
			lines: []string{"# editorconfig-checker-disable-line rule:indent-size"},
			want:  []config.DisabledChecks{{IndentSize: true}},
		},
		{
			name:  "a reason without rules disables everything",
			lines: []string{"# editorconfig-checker-disable-line because of the indentation"},
			want:  []config.DisabledChecks{All},
		},
		{
			name:  "the end of the comment without a space",
			lines: []string{"<!-- editorconfig-checker-disable-line rule:max-line-length-->", "/* editorconfig-checker-disable-line rule:max-line-length*/"},
			want:  []config.DisabledChecks{length, length},
		},
		{
			name: "a block, enabled again as a whole",
			lines: []string{
				"# editorconfig-checker-disable rule:indentation rule:max-line-length", "a",
				"# editorconfig-checker-enable", "b",
			},
			want: []config.DisabledChecks{indent.With(length), indent.With(length), none, none},
		},
		{
			name: "a block, enabled again rule by rule",
			lines: []string{
				"# editorconfig-checker-disable rule:indentation rule:max-line-length",
				"# editorconfig-checker-enable rule:indentation",
				"# editorconfig-checker-enable rule:max-line-length",
			},
			want: []config.DisabledChecks{indent.With(length), length, none},
		},
		{
			name:  "one rule enabled in a block that disables everything",
			lines: []string{"# editorconfig-checker-disable", "# editorconfig-checker-enable rule:indentation", "a"},
			want:  []config.DisabledChecks{All, All.Without(indent), All.Without(indent)},
		},
		{
			name: "blocks and lines add up",
			lines: []string{
				"# editorconfig-checker-disable rule:indentation",
				"# editorconfig-checker-disable rule:max-line-length",
				"# editorconfig-checker-disable-next-line rule:trim-trailing-whitespace",
				"a",
				"b",
			},
			want: []config.DisabledChecks{indent, indent.With(length), indent.With(length), indent.With(length).With(trailing), indent.With(length)},
		},
		{
			name:  "different rules for this line and the next",
			lines: []string{"editorconfig-checker-disable-line rule:indentation editorconfig-checker-disable-next-line rule:max-line-length", "a", "b"},
			want:  []config.DisabledChecks{indent, length, none},
		},
		{
			name:  "a skipped line can only skip the next one",
			lines: []string{"editorconfig-checker-disable-next-line", "editorconfig-checker-disable-next-line rule:indentation", "a", "b"},
			want:  []config.DisabledChecks{none, All, indent, none},
		},
		{
			name: "a line where the block and the line before add up to everything is not skipped",
			lines: []string{
				"# editorconfig-checker-disable", "# editorconfig-checker-enable rule:indentation",
				"# editorconfig-checker-disable-next-line rule:indentation",
				"# editorconfig-checker-disable-next-line rule:indentation", "a", "b",
			},
			want: []config.DisabledChecks{All, All.Without(indent), All.Without(indent), All, All, All.Without(indent)},
		},
		{
			name:  "disable-file after the first line is like disable",
			lines: []string{"a", "# editorconfig-checker-disable-file rule:indentation", "b", "# editorconfig-checker-enable"},
			want:  []config.DisabledChecks{none, indent, indent, none},
		},
		{
			name:  "no block starts in a line with a directive for that line or the next",
			lines: []string{"editorconfig-checker-disable editorconfig-checker-disable-line rule:indentation", "editorconfig-checker-disable editorconfig-checker-disable-next-line rule:indentation", "a", "b"},
			want:  []config.DisabledChecks{indent, none, indent, none},
		},
		{
			name:  "a line in a block that disables everything can't skip the next one",
			lines: []string{"# editorconfig-checker-disable", "# editorconfig-checker-disable-next-line", "# editorconfig-checker-enable", "a"},
			want:  []config.DisabledChecks{All, All, none, none},
		},
		{
			name:  "a colon after the directive",
			lines: []string{"# editorconfig-checker-disable-line: rule:indentation"},
			want:  []config.DisabledChecks{indent},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var scanner Scanner
			for i, line := range test.lines {
				got, errs := scanner.Next(line)
				if got != test.want[i] {
					t.Errorf("line %d: got %+v, want %+v", i+1, got, test.want[i])
				}
				if len(errs) > 0 {
					t.Errorf("line %d: unexpected errors %v", i+1, errs)
				}
			}
		})
	}
}

func TestScannerErrors(t *testing.T) {
	const fileOnly = " only works with editorconfig-checker-disable-file in the first line"
	const inComment = " in an editorconfig-checker comment"
	tests := []struct {
		name  string
		lines []string
		want  config.DisabledChecks
		errs  []string
	}{
		{"unknown", []string{prefix + "disable-line rule:indentatoin"}, config.DisabledChecks{}, []string{`unknown rule "indentatoin"` + inComment}},
		{"empty", []string{prefix + "disable-line rule: indentation"}, config.DisabledChecks{}, []string{`unknown rule ""` + inComment}},
		{"one of two", []string{prefix + "disable-line rule:MaxLineLength rule:max-line-length"}, config.DisabledChecks{MaxLineLength: true}, []string{`unknown rule "MaxLineLength"` + inComment}},
		{"file rule in a block", []string{prefix + "disable rule:charset"}, config.DisabledChecks{}, []string{`rule "charset"` + fileOnly}},
		{"file rule in the first line", []string{prefix + "disable-file rule:charset"}, config.DisabledChecks{Charset: true}, nil},
		{"file rule in the second line", []string{"", prefix + "disable-file rule:charset"}, config.DisabledChecks{}, []string{`rule "charset"` + fileOnly}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var scanner Scanner
			var got config.DisabledChecks
			var messages []string
			for _, line := range test.lines {
				var errs []error
				got, errs = scanner.Next(line)
				for _, err := range errs {
					messages = append(messages, err.Error())
				}
			}
			if got != test.want || !slices.Equal(messages, test.errs) {
				t.Errorf("got %+v and %q, want %+v and %q", got, messages, test.want, test.errs)
			}
		})
	}
}

func TestFile(t *testing.T) {
	tests := []struct {
		line string
		want config.DisabledChecks
	}{
		{"# editorconfig-checker-disable-file", All},
		{"# editorconfig-checker-disable-file generated", All},
		{"# " + prefix + "disable-file rule:charset rule:end-of-line", config.DisabledChecks{Charset: true, EndOfLine: true}},
		{"# " + prefix + "disable-file rule:insert-final-newline rule:max-line-length", config.DisabledChecks{InsertFinalNewline: true, MaxLineLength: true}},
		{"# editorconfig-checker-disable", config.DisabledChecks{}},
		{"# a file", config.DisabledChecks{}},
	}

	for _, test := range tests {
		if got := File(test.line); got != test.want {
			t.Errorf("%s: got %+v, want %+v", test.line, got, test.want)
		}
	}
}
