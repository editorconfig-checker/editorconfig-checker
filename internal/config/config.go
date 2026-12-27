// Package config contains functions and structs related to config
package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/editorconfig/editorconfig-core-go/v2"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/logger"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/outputformat"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/utils"
	// x-release-please-end
)

//go:embed binary-extensions.json
var binaryExtensionsJSON []byte

func binaryExtensionPattern() string {
	var extensions []string
	if err := json.Unmarshal(binaryExtensionsJSON, &extensions); err != nil {
		panic(fmt.Errorf("invalid binary-extensions.json: %w", err))
	}
	for i, extension := range extensions {
		extensions[i] = regexp.QuoteMeta(extension)
	}
	return `\.(` + strings.Join(extensions, "|") + `)$`
}

// DefaultExcludes is the regular expression for ignored files
var DefaultExcludes = strings.Join(defaultExcludes, "|")

// defaultExcludes are an array to produce the correct string from
var defaultExcludes = []string{
	// source control related files and folders
	"(^|/)\\.git/",
	"(^|/)\\.jj/",
	// package manager, generated, & lock files
	// GitHub Actions
	"(^|/)\\.github/workflows/actions\\.lock$",
	// Bun
	"bun\\.lock$",
	// Cargo (Rust)
	"Cargo\\.lock$",
	"(^|/)target/",
	// Composer (PHP)
	"composer\\.lock$",
	// RubyGems (Ruby)
	"Gemfile\\.lock$",
	// Go Modules (Go)
	"go\\.(mod|sum|work|work\\.sum)$",
	// Gradle (Java)
	"gradle/wrapper/gradle-wrapper\\.properties$",
	"gradlew(\\.bat)?$",
	"(buildscript-)?gradle\\.lockfile?$",
	// Maven (Java)
	"\\.mvn/wrapper/maven-wrapper\\.properties$",
	"\\.mvn/wrapper/MavenWrapperDownloader\\.java$",
	"mvnw(\\.cmd)?$",
	// Nix
	"flake\\.lock$",
	// NodeJS
	"(^|/)node_modules/",
	// npm (NodeJS)
	"npm-shrinkwrap\\.json$",
	"package-lock\\.json$",
	// pip (Python)
	"Pipfile\\.lock$",
	// Poetry (Python)
	"poetry\\.lock$",
	// pnpm (NodeJS)
	"pnpm-lock\\.yaml$",
	// Terraform & OpenTofu
	"\\.terraform\\.lock\\.hcl$",
	// uv (Python)
	"uv\\.lock$",
	// Buf (Protobuf)
	"buf\\.lock$",
	// yarn (NodeJS)
	"\\.pnp\\.c?js$",
	"\\.pnp\\.loader\\.mjs$",
	"(^|/)\\.yarn/",
	"yarn\\.lock$",
	// Ansible
	"(^|/)\\.ansible/",
	binaryExtensionPattern(),
	// additional binary and image extensions
	"\\.age$",
	"\\.avif$",
	"\\.svg$",
	"\\.gpg$",
	// log & (git) patch files
	"\\.log$",
	"\\.patch$",
	// generated or minified CSS and JavaScript files
	"\\.(css|js)\\.map$",
	"min\\.(css|js)$",
	// emacs backup files
	"~$",
}

// keep synced with pkg/validation/validation.go#L20 (but no escaping)
var defaultAllowedContentTypes = []string{
	"text/",
	"application/octet-stream",
	"application/ecmascript",
	"application/json",
	"application/x-ndjson",
	"application/xml",
	"+json",
	"+xml",
}

// Config struct, contains everything a config can contain
type Config struct {
	// CLI
	ShowVersion bool
	Help        bool
	DryRun      bool
	Fix         bool
	Path        string

	// CONFIG FILE
	Version             string
	Verbose             bool
	Format              outputformat.OutputFormat
	Debug               bool
	IgnoreDefaults      bool
	SpacesAfterTabs     bool
	NoColor             bool
	Exclude             []string
	AllowedContentTypes []string
	PassedFiles         []string
	Disable             DisabledChecks

	// MISC
	Logger             *logger.Logger
	EditorconfigConfig *editorconfig.Config

	// CACHE
	excludeRegexp *regexp.Regexp
}

// DisabledChecks is a Struct which represents disabled checks
type DisabledChecks struct {
	Charset                bool
	EndOfLine              bool
	Indentation            bool
	InsertFinalNewline     bool
	TrimTrailingWhitespace bool
	IndentSize             bool
	MaxLineLength          bool
}

// With returns the checks that are disabled in d or in other
func (d DisabledChecks) With(other DisabledChecks) DisabledChecks {
	return DisabledChecks{
		Charset:                d.Charset || other.Charset,
		EndOfLine:              d.EndOfLine || other.EndOfLine,
		Indentation:            d.Indentation || other.Indentation,
		InsertFinalNewline:     d.InsertFinalNewline || other.InsertFinalNewline,
		TrimTrailingWhitespace: d.TrimTrailingWhitespace || other.TrimTrailingWhitespace,
		IndentSize:             d.IndentSize || other.IndentSize,
		MaxLineLength:          d.MaxLineLength || other.MaxLineLength,
	}
}

// Without returns the checks that are disabled in d, but not in other
func (d DisabledChecks) Without(other DisabledChecks) DisabledChecks {
	return DisabledChecks{
		Charset:                d.Charset && !other.Charset,
		EndOfLine:              d.EndOfLine && !other.EndOfLine,
		Indentation:            d.Indentation && !other.Indentation,
		InsertFinalNewline:     d.InsertFinalNewline && !other.InsertFinalNewline,
		TrimTrailingWhitespace: d.TrimTrailingWhitespace && !other.TrimTrailingWhitespace,
		IndentSize:             d.IndentSize && !other.IndentSize,
		MaxLineLength:          d.MaxLineLength && !other.MaxLineLength,
	}
}

// NewConfig initializes a new config
func NewConfig(configPaths []string) *Config {
	var config Config

	config.AllowedContentTypes = defaultAllowedContentTypes
	config.Exclude = []string{}
	config.PassedFiles = []string{}

	config.EditorconfigConfig = &editorconfig.Config{
		Parser: editorconfig.NewCachedParser(),
	}

	var configPath string
	for _, path := range configPaths {
		if utils.IsRegularFile(path) {
			configPath = path
			break
		}
	}
	if configPath == "" && len(configPaths) >= 1 {
		configPath = configPaths[0]
	}
	config.Path = configPath

	config.Logger = logger.GetLogger()

	return &config
}

// Parse parses a config at a given path
func (c *Config) Parse() error {
	if c.Path == "" {
		return nil
	}

	configString, err := os.ReadFile(c.Path)
	if err != nil {
		return err
	}

	tmpConfg := Config{}
	err = json.Unmarshal(configString, &tmpConfg)
	if err != nil {
		return err
	}

	c.Merge(tmpConfg)

	return nil
}

// Merge merges a provided config with a config
func (c *Config) Merge(config Config) {
	if config.DryRun {
		c.DryRun = config.DryRun
	}

	if config.Fix {
		c.Fix = config.Fix
	}

	if config.ShowVersion {
		c.ShowVersion = config.ShowVersion
	}

	if len(config.Version) > 0 {
		c.Version = config.Version
	}

	if config.Help {
		c.Help = config.Help
	}

	if config.Verbose {
		c.Verbose = config.Verbose
	}

	if config.Format.IsValid() {
		c.Format = config.Format
	}

	if config.Debug {
		c.Debug = config.Debug
	}

	if config.NoColor {
		c.NoColor = config.NoColor
	}

	if config.IgnoreDefaults {
		c.IgnoreDefaults = config.IgnoreDefaults
	}

	if config.SpacesAfterTabs {
		c.SpacesAfterTabs = config.SpacesAfterTabs
	}

	if config.Path != "" {
		c.Path = config.Path
	}

	if len(config.Exclude) != 0 {
		c.Exclude = append(c.Exclude, config.Exclude...)
	}

	if len(config.AllowedContentTypes) != 0 {
		c.AllowedContentTypes = append(c.AllowedContentTypes, config.AllowedContentTypes...)
	}

	if len(config.PassedFiles) != 0 {
		c.PassedFiles = config.PassedFiles
	}

	c.Disable = c.Disable.With(config.Disable)

	if c.Logger == nil {
		c.Logger = logger.GetLogger()
	}
	c.Logger.Configure(&logger.Logger{
		VerboseEnabled: c.Verbose || config.Verbose,
		DebugEnabled:   c.Debug || config.Debug,
		NoColor:        c.NoColor || config.NoColor,
	})
}

// GetExcludesAsRegularExpression returns the excludes as a combined regular expression
func (c *Config) GetExcludesAsRegularExpression() string {
	if c.IgnoreDefaults {
		return strings.Join(c.Exclude, "|")
	}
	return strings.Join(append(c.Exclude, DefaultExcludes), "|")
}

// CachedExcludesAsRegexp returns the excludes as a compiled regular expression
// The regexp compilation is cached
// Note: This is not thread-safe
func (c *Config) CachedExcludesAsRegexp() (*regexp.Regexp, error) {
	if c.excludeRegexp == nil {
		rawRegexp := c.GetExcludesAsRegularExpression()
		re, err := regexp.Compile(rawRegexp)
		if err != nil {
			return nil, err
		}
		c.excludeRegexp = re
	}
	return c.excludeRegexp, nil
}

// DefaultExcludesList returns a copy of default exclude patterns.
func DefaultExcludesList() []string {
	return append([]string(nil), defaultExcludes...)
}

// GetExcludePatterns returns all active exclude patterns in evaluation order.
func (c *Config) GetExcludePatterns() []string {
	var patterns []string
	if len(c.Exclude) > 0 {
		patterns = append(patterns, c.Exclude...)
	}
	if !c.IgnoreDefaults {
		patterns = append(patterns, defaultExcludes...)
	}
	return patterns
}

// Save saves the config to it's Path
func (c Config) Save(version string) error {
	if utils.IsRegularFile(c.Path) {
		return fmt.Errorf("file `%s` already exists", c.Path)
	}

	type writtenConfig struct {
		Version             string
		Verbose             bool
		Format              string
		Debug               bool
		IgnoreDefaults      bool
		SpacesAfterTabs     bool
		NoColor             bool
		Exclude             []string
		AllowedContentTypes []string
		PassedFiles         []string
		Disable             DisabledChecks
	}

	configJSON, _ := json.MarshalIndent(writtenConfig{Version: version}, "", "  ")
	configString := strings.ReplaceAll(string(configJSON[:]), "null", "[]")
	err := os.WriteFile(c.Path, []byte(configString), 0o644)

	return err
}

// String returns the config in a readable form
func (c Config) String() string {
	j, _ := json.Marshal(c)
	return string(j)
}
