// Package directive reads the comments that turn checks off inside a file
package directive

import (
	"fmt"
	"regexp"
	"strings"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	// x-release-please-end
)

const prefix = "editorconfig-checker-"

const (
	disable         = "disable"
	disableFile     = "disable-file"
	disableLine     = "disable-line"
	disableNextLine = "disable-next-line"
	enable          = "enable"
)

var (
	// longer directives come first, since the shorter ones are a prefix of them
	directiveRegexp = regexp.MustCompile(prefix + `(disable-file|disable-next-line|disable-line|disable|enable)((?:[\s,:]+rule:[\w-]*)*)`)
	ruleRegexp      = regexp.MustCompile(`rule:([\w-]*)`)
)

// All has every check disabled, which is what a directive without rules does
var All = config.DisabledChecks{
	Charset:                true,
	EndOfLine:              true,
	Indentation:            true,
	InsertFinalNewline:     true,
	TrimTrailingWhitespace: true,
	IndentSize:             true,
	MaxLineLength:          true,
}

// lineRules are the rules of the checks that look at a single line, named like the -disable-* flags
var lineRules = map[string]config.DisabledChecks{
	"indent-size":              {IndentSize: true},
	"indentation":              {Indentation: true, IndentSize: true},
	"max-line-length":          {MaxLineLength: true},
	"trim-trailing-whitespace": {TrimTrailingWhitespace: true},
}

// fileRules are the rules of the checks that look at the whole file, so only disable-file can name them
var fileRules = map[string]config.DisabledChecks{
	"charset":              {Charset: true},
	"end-of-line":          {EndOfLine: true},
	"insert-final-newline": {InsertFinalNewline: true},
}

// directives holds the checks that each kind of directive in a line names
type directives map[string]config.DisabledChecks

// parse returns the directives of a line, and an error for each rule that they can't have.
// Only the first line of a file can have rules of checks that look at the whole file.
func parse(line string, isFirst bool) (found directives, errs []error) {
	if !strings.Contains(line, prefix) {
		return nil, nil
	}
	found = directives{}
	for _, match := range directiveRegexp.FindAllStringSubmatch(line, -1) {
		kind, rules := match[1], ruleRegexp.FindAllStringSubmatch(match[2], -1)
		checks := All
		if len(rules) > 0 {
			checks = config.DisabledChecks{}
		}
		for _, rule := range rules {
			// the end of the comment can follow without a space: <!-- ... rule:indentation-->
			name := strings.TrimRight(rule[1], "-")
			named, ok := lineRules[name]
			if !ok {
				named, ok = fileRules[name]
				if !ok {
					errs = append(errs, fmt.Errorf("unknown rule %q in an editorconfig-checker comment", name))
				} else if kind != disableFile || !isFirst {
					errs = append(errs, fmt.Errorf("rule %q only works with editorconfig-checker-disable-file in the first line", name))
					continue
				}
			}
			checks = checks.With(named)
		}
		found[kind] = found[kind].With(checks)
	}
	return found, errs
}

// File returns the checks that the first line of a file disables for the whole file
func File(firstLine string) config.DisabledChecks {
	found, _ := parse(firstLine, true)
	return found[disableFile]
}

// Scanner follows the directives through the lines of a file
type Scanner struct {
	started     bool
	block, next config.DisabledChecks
}

// Next takes the next line of the file. It returns the checks that are disabled for this line,
// and an error for each rule that its directives can't have.
func (s *Scanner) Next(line string) (config.DisabledChecks, []error) {
	found, errs := parse(line, !s.started)
	s.started = true

	s.block = s.block.Without(found[enable])
	disabled, skipped := s.block.With(s.next), s.next == All
	s.next = config.DisabledChecks{}

	// The directives of a skipped line have no effect, but disable-next-line can be repeated.
	if skipped {
		s.next = found[disableNextLine]
		return disabled, errs
	}
	if s.block == All {
		return disabled, errs
	}

	s.next = found[disableNextLine]
	_, hasLine := found[disableLine]
	_, hasNextLine := found[disableNextLine]
	if !hasLine && !hasNextLine {
		// disable-file only works in the first line, elsewhere it is like disable
		s.block = s.block.With(found[disable]).With(found[disableFile])
	}
	return disabled.With(s.block).With(found[disableLine]), errs
}
