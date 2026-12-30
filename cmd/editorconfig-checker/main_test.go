package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/outputformat"
	// x-release-please-end
)

var mainHasRun chan int

func captureReturnCode(code int) {
	mainHasRun <- code
	runtime.Goexit()
}

func setArguments(t *testing.T, args ...string) {
	t.Helper()

	initialArgs := os.Args
	t.Cleanup(func() {
		os.Args = initialArgs
	})

	// os.Args needs to have the binary as the first element
	os.Args = append([]string{"editorconfig-checker"}, args...)
}

func runWithArguments(t *testing.T, args ...string) (string, int) {
	t.Helper()
	setArguments(t, args...)
	outputBuffer := new(bytes.Buffer)
	loggerInjectionHook = func() {
		currentConfig.Logger.SetWriter(outputBuffer)
	}
	go main()
	exitCode := <-mainHasRun // must not be inlined into the return statement, since we need to wait for main() to exist before trying to read the buffer
	return outputBuffer.String(), exitCode
}

func TestMainOurCodebase(t *testing.T) {
	cdRelativeToRepo(t, "")
	output, lastSeenCode := runWithArguments(t, "--debug", "--verbose")
	if lastSeenCode != exitCodeNormal {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeNormal)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainMissingExplicitConfig(t *testing.T) {
	cdRelativeToRepo(t, "")
	output, lastSeenCode := runWithArguments(t, "--debug", "--verbose", "--config", "/nonexistant")
	if lastSeenCode != exitCodeConfigFileNotFound {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeConfigFileNotFound)
		t.Logf("Output:\n%s", output)
	}
}
func TestMainWithFilesGiven(t *testing.T) {
	cdRelativeToRepo(t, "")
	output, lastSeenCode := runWithArguments(t, "--debug", "--verbose", "README.md")
	if lastSeenCode != exitCodeNormal {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeNormal)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainFixesFilesBeforeChecking(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[*]\ntrim_trailing_whitespace = true\ninsert_final_newline = true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("value  "), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--fix", "--verbose", path)
	if code != exitCodeNormal {
		t.Fatalf("fix command exited with %d", code)
	}
	if !strings.Contains(output, "Fixed") {
		t.Fatalf("verbose fix output did not report the changed file: %s", output)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "value\n" {
		t.Fatalf("got %q, want %q", got, "value\\n")
	}
}

func TestMainFixWithEndOfLineDisabledStillChecksFinalNewline(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[*]\nend_of_line = lf\ninsert_final_newline = true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("value\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	_, code := runWithArguments(t, "--fix", "--disable-end-of-line", path)
	if code != exitCodeNormal {
		t.Fatalf("fix command exited with %d for a file whose final newline is valid", code)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "value\r\n" {
		t.Fatalf("got %q, want original CRLF content", got)
	}
}

func TestMainFixReportsEditorconfigError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[*\n"), 0644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("value  "), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--fix", path)
	if code != exitCodeErrorOccurred {
		t.Fatalf("fix command exited with %d, output: %s", code, output)
	}
	if !strings.Contains(output, "cannot load") {
		t.Fatalf("fix command did not report editorconfig load failure: %s", output)
	}
}

func TestMainFixReportsEditorconfigWarning(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[*]\ntrim_trailing_whitespace = maybe\n"), 0644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("value  \n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--fix", path)
	if code != exitCodeNormal {
		t.Fatalf("fix command exited with %d, output: %s", code, output)
	}
	if !strings.Contains(output, "not an acceptable value") {
		t.Fatalf("fix command did not report editorconfig warning: %s", output)
	}
}

func TestMainInitializingANewConfig(t *testing.T) {
	dir := t.TempDir()

	output, lastSeenCode := runWithArguments(t, "--debug", "--verbose", "--init", "--config", dir+"/testwriteconfig.json")
	if lastSeenCode != exitCodeNormal {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeNormal)
		t.Logf("Output:\n%s", output)
	}

	// do the same test a second time, trying to "overwrite" the existing file
	output, lastSeenCode = runWithArguments(t, "--debug", "--verbose", "--init", "--config", dir+"/testwriteconfig.json")
	// but now we expect it to fail since it does not want to overwrite the existing file
	if lastSeenCode != exitCodeErrorOccurred {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeErrorOccurred)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainLoadingAncientConfig(t *testing.T) {
	output, lastSeenCode := runWithArguments(t, "--debug", "--verbose", "--config", "testdata/ancient-config.json")
	if lastSeenCode != exitCodeErrorOccurred {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeErrorOccurred)
		t.Logf("Output:\n%s", output)
	}
	if !strings.Contains(output, "Version from config file is not the same as the version of the binary") {
		t.Errorf("main did not report the config file version mismatch\nOutput:\n%s", output)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainShowVersion(t *testing.T) {
	output, lastSeenCode := runWithArguments(t, "--version")
	if lastSeenCode != exitCodeNormal {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeNormal)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainShowHelp(t *testing.T) {
	output, lastSeenCode := runWithArguments(t, "--help")
	if lastSeenCode != exitCodeNormal {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeNormal)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainDryRun(t *testing.T) {
	cdRelativeToRepo(t, "")
	output, lastSeenCode := runWithArguments(t, "--dry-run")
	if lastSeenCode != exitCodeNormal {
		t.Errorf("main exited with return code %d, but we expected %d", lastSeenCode, exitCodeNormal)
		t.Logf("Output:\n%s", output)
	}
}

func TestMainColorSupport(t *testing.T) {
	type env map[string]string
	type args []string

	// Otherwise the first test fails...
	t.Setenv("NO_COLOR", "")

	// these snapshots capture the coloring of the default format, which the
	// autodetected `github-actions` format would replace when running inside a CI
	simulateNoCI(t)

	tests := []struct {
		name string
		env  env
		args args
	}{
		{"no-envvar-no-arg", env{}, args{}},
		{"envvar-no-arg", env{"NO_COLOR": "1"}, args{}},
		{"no-envvar-color-off", env{}, args{"--no-color"}},
		{"no-envvar-color-on", env{}, args{"--color"}},
		// test that arguments win over env var
		{"envvar-color-off", env{"NO_COLOR": "1"}, args{"--no-color"}},
		{"envvar-color-on", env{"NO_COLOR": "1"}, args{"--color"}},
		// test that the last argument wins
		{"no-envvar-color-offon", env{}, args{"--no-color", "--color"}},
		{"no-envvar-color-onoffon", env{}, args{"--color", "--no-color", "--color"}},
		// test that boolean values in the env var work correctly
		{"envvar-true", env{"NO_COLOR": "true"}, args{}},
		{"envvar-false", env{"NO_COLOR": "false"}, args{}},
		{"envvar-zero", env{"NO_COLOR": "0"}, args{}},
		// test that pure string values are correctly handled as setting NoColor
		{"envvar-yes", env{"NO_COLOR": "yes"}, args{}},
		{"envvar-no", env{"NO_COLOR": "no"}, args{}},
		{"envvar-stringval", env{"NO_COLOR": "some test value that nobody would set"}, args{}},
		// `-format github-actions` defaults to no-color since ANSI escape codes
		// break GitHub Actions annotation parsing (#537). An explicit --color
		// flag overrides the default.
		{"format-github-actions-no-color", env{}, args{"--format", "github-actions"}},
		{"format-github-actions-color-override", env{}, args{"--color", "--format", "github-actions"}},
	}

	// we use the error message of a missing config file to test the coloredness of the output
	defaultArgs := []string{
		`--exclude=""`, "--ignore-defaults",
		"testdata/trailing-whitespace.txt",
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for name, value := range test.env {
				t.Setenv(name, value)
			}
			args := append(test.args, defaultArgs...)
			output, _ := runWithArguments(t, args...)
			snaps.MatchSnapshot(t, output)
		})
	}
}

// the environment running these tests may be a CI itself, so tests that depend on
// the detected environment have to pin it instead of inheriting the ambient one
func simulateDetectedFormat(t *testing.T, format outputformat.OutputFormat, detected bool) {
	t.Helper()

	initialDetectOutputFormat := detectOutputFormat
	t.Cleanup(func() {
		detectOutputFormat = initialDetectOutputFormat
	})

	detectOutputFormat = func() (outputformat.OutputFormat, bool) {
		return format, detected
	}
}

func simulateGithubActions(t *testing.T) {
	t.Helper()

	simulateDetectedFormat(t, outputformat.GithubActions, true)
}

func simulateNoCI(t *testing.T) {
	t.Helper()

	simulateDetectedFormat(t, outputformat.Default, false)
}

func expectFormatAfterParsing(t *testing.T, expectedFormat outputformat.OutputFormat, args ...string) {
	t.Helper()

	setArguments(t, args...)
	parseArguments()

	if currentConfig.Format != expectedFormat {
		t.Errorf("the output format was %q, but we expected %q", currentConfig.Format, expectedFormat)
	}
}

func TestMainFormatIsAutodetectedInsideGithubActions(t *testing.T) {
	simulateGithubActions(t)

	expectFormatAfterParsing(t, outputformat.GithubActions)
}

func TestMainFormatIsNotAutodetectedOutsideOfCI(t *testing.T) {
	simulateNoCI(t)

	// nothing sets a format, so it stays unset and `error.PrintErrors` falls back to the default format
	expectFormatAfterParsing(t, "")
}

func TestMainExplicitArgumentWinsOverTheAutodetectedFormat(t *testing.T) {
	simulateGithubActions(t)

	expectFormatAfterParsing(t, outputformat.GCC, "--format", "gcc")
}

func TestMainConfigurationFileWinsOverTheAutodetectedFormat(t *testing.T) {
	simulateGithubActions(t)

	expectFormatAfterParsing(t, outputformat.GCC, "--config", "testdata/format-gcc.json")
}

func TestMainExplicitArgumentWinsOverTheConfigurationFile(t *testing.T) {
	simulateGithubActions(t)

	expectFormatAfterParsing(t, outputformat.Codeclimate, "--config", "testdata/format-gcc.json", "--format", "codeclimate")
}

func TestMainExplicitArgumentIsUnaffectedOutsideOfCI(t *testing.T) {
	simulateNoCI(t)

	expectFormatAfterParsing(t, outputformat.GCC, "--format", "gcc")
}

func TestMainConfigurationFileIsUnaffectedOutsideOfCI(t *testing.T) {
	simulateNoCI(t)

	expectFormatAfterParsing(t, outputformat.GCC, "--config", "testdata/format-gcc.json")
}

func TestMainAutodetectedFormatDisablesColor(t *testing.T) {
	simulateGithubActions(t)

	output, _ := runWithArguments(t, `--exclude=""`, "--ignore-defaults", "testdata/trailing-whitespace.txt")
	snaps.MatchSnapshot(t, output)
}

// a little Helper to set the current working dir relative to the repository root,
// and return to the previous working directory once the test completes
func cdRelativeToRepo(t *testing.T, path string) {
	t.Helper()
	newdir := "../../" + path
	t.Chdir(newdir)
}

func TestMainExplicitExcludedFileWarnsAndExitsZero(t *testing.T) {
	dir := t.TempDir()
	patchFile := filepath.Join(dir, "changes.patch")
	if err := os.WriteFile(patchFile, []byte("diff\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--no-color", "changes.patch")
	if code != exitCodeNormal {
		t.Errorf("expected exit code %d, got %d", exitCodeNormal, code)
	}
	expected := "skipped: changes.patch (excluded by pattern \\.patch$)"
	if !strings.Contains(output, expected) {
		t.Errorf("expected %q in output, got %q", expected, output)
	}
}

func TestMainExplicitExcludedFileWithCustomExclude(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.custom")
	if err := os.WriteFile(file, []byte("trailing \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--no-color", "-exclude", `\.custom$`, "test.custom")
	if code != exitCodeNormal {
		t.Errorf("expected exit code %d, got %d", exitCodeNormal, code)
	}
	expected := "skipped: test.custom (excluded by pattern \\.custom$)"
	if !strings.Contains(output, expected) {
		t.Errorf("expected %q in output, got %q", expected, output)
	}
}

func TestMainExplicitExcludedFileWithIgnoreDefaultsChecksFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[*]\ninsert_final_newline = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	patchFile := filepath.Join(dir, "changes.patch")
	if err := os.WriteFile(patchFile, []byte("no final newline"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--no-color", "--ignore-defaults", "changes.patch")
	if code != exitCodeErrorOccurred {
		t.Errorf("expected exit code %d because file was checked and has violation, got %d", exitCodeErrorOccurred, code)
	}
	if strings.Contains(output, "skipped: changes.patch") {
		t.Errorf("expected file not to be skipped when --ignore-defaults is active, output: %s", output)
	}
}

func TestMainExplicitMixedFilesValidAndExcluded(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[*]\ninsert_final_newline = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	patchFile := filepath.Join(dir, "changes.patch")
	if err := os.WriteFile(patchFile, []byte("content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	validFile := filepath.Join(dir, "valid.txt")
	if err := os.WriteFile(validFile, []byte("valid\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	output, code := runWithArguments(t, "--no-color", "valid.txt", "changes.patch")
	if code != exitCodeNormal {
		t.Errorf("expected exit code %d, got %d", exitCodeNormal, code)
	}
	if !strings.Contains(output, "skipped: changes.patch (excluded by pattern \\.patch$)") {
		t.Errorf("expected skip warning for changes.patch, got %s", output)
	}
}

func TestMainJUnit(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".editorconfig", []byte("root = true\n[*]\ntrim_trailing_whitespace = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("a&b.txt", []byte("one \ntwo \n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output, code := runWithArguments(t, "--format", "junit", "--debug", "--verbose", "a&b.txt")
	if code != exitCodeErrorOccurred {
		t.Fatalf("expected a validation failure, got exit code %d", code)
	}
	var suite struct {
		XMLName  xml.Name `xml:"testsuite"`
		Tests    int      `xml:"tests,attr"`
		Failures int      `xml:"failures,attr"`
		Case     struct {
			Name    string `xml:"name,attr"`
			Failure string `xml:"failure"`
		} `xml:"testcase"`
	}
	if err := xml.Unmarshal([]byte(output), &suite); err != nil {
		t.Fatal(err)
	}
	if suite.Tests != 1 || suite.Failures != 1 || suite.Case.Name != "a&b.txt" ||
		!strings.Contains(suite.Case.Failure, "1-2:") || !strings.HasSuffix(output, "</testsuite>\n") {
		t.Errorf("unexpected JUnit report: %s", output)
	}
}

func TestReturnCodeInterface(t *testing.T) {
	// These constants are possibly used by external processes, so we must not change them
	if exitCodeNormal != 0 {
		t.Errorf("Return code for a normal condition was %d, but we expected 0", exitCodeNormal)
	}
	if exitCodeErrorOccurred != 1 {
		t.Errorf("Return code for an error condition was %d, but we expected 1", exitCodeErrorOccurred)
	}
	if exitCodeConfigFileNotFound != 2 {
		t.Errorf("Return code for a nonexistant config file was %d, but we expected 2", exitCodeConfigFileNotFound)
	}
}

func TestMain(m *testing.M) {
	exitProxy = captureReturnCode
	mainHasRun = make(chan int)

	os.Exit(m.Run())
}
