package config

import (
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/logger"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/outputformat"

	// x-release-please-end

	"github.com/gkampitakis/go-snaps/snaps"
)

var (
	rootConfigFilePath        = []string{"../../.editorconfig-checker.json"}
	configWithIgnoredDefaults = []string{"../../testfiles/.editorconfig-checker.json"}
)

func TestNewConfig(t *testing.T) {
	actual := NewConfig([]string{"abc"})
	var expected Config

	if actual == &expected {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestConfigFileNotFoundReturnsFirstPath(t *testing.T) {
	configFileName := "abc"
	c := NewConfig([]string{configFileName})
	if c.Path != configFileName {
		t.Errorf("expected NewConfig.Path to be set to %s, but it was set to %s", configFileName, c.Path)
	}
}

func TestNoConfigFileFoundInMultiplePathsReturnsFirstPath(t *testing.T) {
	configFileName := "abc"
	c := NewConfig([]string{configFileName, "irrelevant, but nonexistant config file"})
	if c.Path != configFileName {
		t.Errorf("expected NewConfig.Path to be set to %s, but it was set to %s", configFileName, c.Path)
	}
}

func TestConfigFileFirstFoundInMultiplePaths(t *testing.T) {
	c := NewConfig([]string{"abc", rootConfigFilePath[0], configWithIgnoredDefaults[0]})
	if c.Path != rootConfigFilePath[0] {
		t.Errorf("expected %s, got %s", rootConfigFilePath[0], c.Path)
	}
}

func TestParsingAnConfigWithoutSettingAFile(t *testing.T) {
	c := NewConfig([]string{})
	err := c.Parse()
	if err != nil {
		t.Error("parsing an config without setting a file to parse failed unexpectedly")
	}
}

func TestGetExcludesAsRegularExpression(t *testing.T) {
	c := NewConfig(rootConfigFilePath)
	if err := c.Parse(); err != nil {
		t.Fatal(err)
	}

	re := regexp.MustCompile(c.GetExcludesAsRegularExpression())
	check := func(path string, want bool) {
		t.Helper()
		if got := re.MatchString(path); got != want {
			t.Errorf("IgnoreDefaults=%t: excluded %q = %t, want %t", c.IgnoreDefaults, path, got, want)
		}
	}

	check("music/album/song.flac", true)
	check("video/movie.mkv", true)
	check("song.flac.txt", false)
	check("songxflac", false)
	check("secrets/token.age", true)
	check("secrets/token.age.txt", false)
	check("flake.lock", true)
	check("sub/flake.lock", true)
	check("bun.lock", true)
	check("song.FLAC", false)
	check("image.png", true)
	check("icon.svg", true)
	check("src/.git/config", true)
	check("testfiles/example.txt", true)
	check("testdata/example.txt", true)
	check(".github/workflows/actions.lock", true)
	check("project/.github/workflows/actions.lock", true)
	check(".github/workflows/ci.yml", false)
	check("actions.lock", false)

	c.IgnoreDefaults = true
	re = regexp.MustCompile(c.GetExcludesAsRegularExpression())
	check("music/album/song.flac", false)
	check("testfiles/example.txt", true)
}

func TestMerge(t *testing.T) {
	modifiedConfig := NewConfig([]string{"../../.editorconfig-checker.json"})

	err := modifiedConfig.Parse()
	if err != nil {
		t.Errorf("Expected to parse a config without errors, got %v", err)
	}

	emptyConfig := Config{}
	modifiedConfig.Merge(emptyConfig)

	parsedConfig := NewConfig([]string{"../../.editorconfig-checker.json"})
	_ = parsedConfig.Parse()

	if !reflect.DeepEqual(modifiedConfig, parsedConfig) {
		t.Errorf("Expected a parsed config and a parsed config merged with an empty config to be the same config, got %v and %v", modifiedConfig, parsedConfig)
	}

	mergeConfig := Config{
		ShowVersion:         true,
		Version:             "v4.1.0", // x-release-please-version
		Help:                true,
		DryRun:              true,
		Fix:                 true,
		Path:                "some-other",
		Verbose:             true,
		Format:              "default",
		Debug:               true,
		NoColor:             true,
		IgnoreDefaults:      true,
		SpacesAfterTabs:     true,
		Exclude:             []string{"some-other"},
		PassedFiles:         []string{"src"},
		AllowedContentTypes: []string{"xml/"},
		Disable: DisabledChecks{
			TrimTrailingWhitespace: true,
			EndOfLine:              true,
			InsertFinalNewline:     true,
			Indentation:            true,
			IndentSize:             true,
			MaxLineLength:          true,
			Charset:                true,
		},
		Logger: logger.GetLogger(),
	}

	modifiedConfig.Merge(mergeConfig)

	mergeConfig.AllowedContentTypes = []string{"text/", "application/octet-stream", "application/ecmascript", "application/json", "application/x-ndjson", "application/xml", "+json", "+xml", "xml/"}
	mergeConfig.Exclude = []string{"testfiles", "testdata", "some-other"}

	expected := mergeConfig
	// the following set the properties that cannot be specified directly in mergeConfig above, but would cause the test to fail if left unchanged
	expected.Logger.VerboseEnabled = true
	expected.Logger.DebugEnabled = true
	expected.Logger.NoColor = true
	expected.EditorconfigConfig = modifiedConfig.EditorconfigConfig

	if !reflect.DeepEqual(modifiedConfig, &expected) {
		t.Errorf("%#v", &expected)
		t.Errorf("%#v", modifiedConfig)
		t.Errorf("Expected, got %#v and %#v", modifiedConfig, &expected)
	}

	config := Config{Path: "./.editorconfig-checker.json"}
	err = config.Parse()

	if err == nil {
		t.Errorf("Expected an error to happen when parsing an unexisting file, got %v", err)
	}

	config = Config{Path: "./../../testfiles/.malformed.editorconfig-checker.json"}
	err = config.Parse()

	if err == nil {
		t.Errorf("Expected an error to happen when parsing an unexisting file, got %v", err)
	}
}

func TestParse(t *testing.T) {
	c := NewConfig([]string{"../../testfiles/.editorconfig-checker.json"})
	_ = c.Parse()

	if c.Verbose != true ||
		c.Debug != true ||
		c.IgnoreDefaults != true ||
		!reflect.DeepEqual(c.Exclude, []string{"testfiles"}) ||
		!reflect.DeepEqual(c.AllowedContentTypes, []string{"text/", "application/octet-stream", "application/ecmascript", "application/json", "application/x-ndjson", "application/xml", "+json", "+xml", "hey"}) ||
		c.SpacesAfterTabs != true ||
		c.Disable.EndOfLine != false ||
		c.Disable.TrimTrailingWhitespace != false ||
		c.Disable.InsertFinalNewline != false ||
		c.Disable.Indentation != false ||
		c.Disable.Charset != false {
		t.Error(c.AllowedContentTypes)
		t.Errorf("Expected config to have values from test file, got %v", c)
	}
}

func TestSave(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "config")
	c := NewConfig([]string{configFile})
	if c.Save("VERSION") != nil {
		t.Error("Should create the config")
	}

	if c.Save("VERSION") == nil {
		t.Error("Should produce an error")
	}
}

func TestString(t *testing.T) {
	c := NewConfig([]string{"../../.editorconfig-checker.json"})
	_ = c.Parse()
	c.Format = outputformat.Default

	snaps.MatchJSON(t, c.String())
}

func TestDefaultExcludesAnchoring(t *testing.T) {
	re, err := regexp.Compile(DefaultExcludes)
	if err != nil {
		t.Fatalf("DefaultExcludes should compile, got: %v", err)
	}

	excluded := []string{
		"node_modules/foo/index.js",
		"packages/a/node_modules/foo/index.js",
		"target/debug/main",
		"crates/a/target/debug/main",
		".github/workflows/actions.lock",
		"packages/a/.github/workflows/actions.lock",
	}
	for _, path := range excluded {
		if !re.MatchString(path) {
			t.Errorf("expected %q to match the default excludes", path)
		}
	}

	notExcluded := []string{
		"my_node_modules/foo/index.js",
		"not_target/main.go",
		"actions.lock",
		".github/workflows/actions.lock.example",
		"docs/my.github/workflows/actions.lock",
		"docs/.github/fixtures/actions.lock",
	}
	for _, path := range notExcluded {
		if re.MatchString(path) {
			t.Errorf("expected %q to not match the default excludes", path)
		}
	}
}

func TestGetExcludePatterns(t *testing.T) {
	c := Config{}
	patterns := c.GetExcludePatterns()
	if len(patterns) == 0 {
		t.Fatalf("expected default exclude patterns, got empty slice")
	}
	if patterns[0] != "(^|/)\\.git/" {
		t.Errorf("expected first pattern to be (^|/)\\.git/, got %s", patterns[0])
	}

	c.Exclude = []string{"custom_exclude"}
	patternsWithCustom := c.GetExcludePatterns()
	if len(patternsWithCustom) != len(patterns)+1 {
		t.Errorf("expected %d patterns, got %d", len(patterns)+1, len(patternsWithCustom))
	}
	if patternsWithCustom[0] != "custom_exclude" {
		t.Errorf("expected first pattern to be custom_exclude, got %s", patternsWithCustom[0])
	}

	c.IgnoreDefaults = true
	patternsIgnoreDefaults := c.GetExcludePatterns()
	if len(patternsIgnoreDefaults) != 1 || patternsIgnoreDefaults[0] != "custom_exclude" {
		t.Errorf("expected only custom_exclude, got %v", patternsIgnoreDefaults)
	}

	c.Exclude = nil
	patternsEmpty := c.GetExcludePatterns()
	if len(patternsEmpty) != 0 {
		t.Errorf("expected empty patterns when ignoring defaults without custom excludes, got %v", patternsEmpty)
	}
}

func TestDisabledChecksWithAndWithout(t *testing.T) {
	all := DisabledChecks{
		Charset:                true,
		EndOfLine:              true,
		Indentation:            true,
		InsertFinalNewline:     true,
		TrimTrailingWhitespace: true,
		IndentSize:             true,
		MaxLineLength:          true,
	}
	single := []DisabledChecks{
		{Charset: true},
		{EndOfLine: true},
		{Indentation: true},
		{InsertFinalNewline: true},
		{TrimTrailingWhitespace: true},
		{IndentSize: true},
		{MaxLineLength: true},
	}
	var union DisabledChecks
	for _, check := range single {
		rest := all.Without(check)
		if rest == all || rest.With(check) != all {
			t.Errorf("all checks without %+v and with it again: got %+v and %+v", check, rest, rest.With(check))
		}
		if check.Without(check) != (DisabledChecks{}) || check.Without(rest) != check {
			t.Errorf("%+v without itself and without the others: got %+v and %+v", check, check.Without(check), check.Without(rest))
		}
		union = union.With(check)
	}
	if union != all {
		t.Errorf("every check: got %+v, want %+v", union, all)
	}
}

func TestDefaultExcludesList(t *testing.T) {
	list := DefaultExcludesList()
	if len(list) == 0 {
		t.Fatalf("expected non-empty default excludes list")
	}
	list[0] = "modified"
	secondList := DefaultExcludesList()
	if secondList[0] == "modified" {
		t.Errorf("DefaultExcludesList should return an isolated copy")
	}
}
