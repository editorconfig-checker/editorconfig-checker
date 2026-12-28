# editorconfig-checker

<a href="https://www.buymeacoffee.com/mstruebing" target="_blank"><img src="https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png" alt="Buy Me A Coffee" style="height: 41px !important;width: 174px !important;box-shadow: 0px 3px 2px 0px rgba(190, 190, 190, 0.5) !important;-webkit-box-shadow: 0px 3px 2px 0px rgba(190, 190, 190, 0.5) !important;" ></a>

[![ci](https://github.com/editorconfig-checker/editorconfig-checker/actions/workflows/ci.yml/badge.svg)](https://github.com/editorconfig-checker/editorconfig-checker/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/editorconfig-checker/editorconfig-checker/branch/main/graph/badge.svg)](https://codecov.io/gh/editorconfig-checker/editorconfig-checker)
[![Hits-of-Code](https://hitsofcode.com/github/editorconfig-checker/editorconfig-checker?branch=main&label=Hits-of-Code)](https://hitsofcode.com/github/editorconfig-checker/editorconfig-checker/view?branch=main&label=Hits-of-Code)

![Logo](docs/logo.png)

1. [What?](#what)
2. [Quickstart](#quickstart)
3. [Installation](#installation)
4. [Usage](#usage)
5. [Configuration](#configuration)
6. [Excluding](#excluding)
   1. [Excluding Lines](#excluding-lines)
   2. [Excluding Blocks](#excluding-blocks)
   3. [Excluding Paths](#excluding-paths)
      1. [Inline](#inline)
      2. [Default Excludes](#default-excludes)
      3. [Ignoring Default Excludes](#ignoring-default-excludes)
      4. [Manually Excluding](#manually-excluding)
         1. [via configuration](#via-configuration)
         2. [via arguments](#via-arguments)
7. [Charset Setting](#charset-setting)
8. [Continuous Integration](#continuous-integration)
9. [Support](#support)
10. [Contributing](#contributing)
11. [Semantic Versioning Policy](#semantic-versioning-policy)

## What?

![Example Screenshot](docs/screenshot.png)

This is a tool to check if your files consider your `.editorconfig` rules.
Most tools—like linters, for example—only test one filetype and need an extra configuration.
This tool only needs your `.editorconfig` to check all files.

If you don't know about editorconfig already you can read about it here: [editorconfig.org](https://editorconfig.org/).

Currently, implemented editorconfig features are:

- `end_of_line`
- `insert_final_newline`
- `trim_trailing_whitespace`
- `indent_style`
- `indent_size`
- `max_line_length`
- `charset` (see [Charset Setting](#charset-setting) below)

Unsupported features are:

- `spelling_language`
- `tab_width`

## Quickstart

<!-- x-release-please-start-version -->
```shell
VERSION="v4.1.0"
OS="linux"
ARCH="amd64"
curl -O -L -C - https://github.com/editorconfig-checker/editorconfig-checker/releases/download/$VERSION/editorconfig-checker-$OS-$ARCH.tar.gz && \
tar xzf editorconfig-checker-$OS-$ARCH.tar.gz && \
./bin/editorconfig-checker-$OS-$ARCH
```
<!-- x-release-please-end -->

## Installation

You can install **editorconfig-checker** in several ways, depending on your platform and preferences:

### 1. Using Go

If you have Go installed, you can install **editorconfig-checker** with the following command:

<!-- x-release-please-start-major -->
```shell
go install github.com/editorconfig-checker/editorconfig-checker/v4/cmd/editorconfig-checker@latest
```
<!-- x-release-please-end -->

### 2. Download Prebuilt Binaries

Grab a binary from the [release page](https://github.com/editorconfig-checker/editorconfig-checker/releases).


### 3. Using Nix

If you use [Nix](https://nixos.org/):

```shell
nix-env -iA nixpkgs.editorconfig-checker
```

Or, with flakes:

```shell
nix run nixpkgs#editorconfig-checker
```

### 4. Using Docker

You can run **editorconfig-checker** inside a Docker container without installing it locally:

<!-- x-release-please-start-version -->
```shell
docker run --rm --volume=$PWD:/check ghcr.io/editorconfig-checker/editorconfig-checker:4.1.0
```

or

```shell
docker run --rm --volume=$PWD:/check mstruebing/editorconfig-checker:4.1.0
```
<!-- x-release-please-end -->

This command mounts your current directory into the container and runs the check inside it.

See also: [Docker Hub: mstruebing/editorconfig-checker](https://hub.docker.com/r/mstruebing/editorconfig-checker)

### 5. Using mise (Polyglot Tool Version Manager)

If you use [mise](https://github.com/jdx/mise), install with:

```shell
mise use -g editorconfig-checker@latest
```

### 6. Using Homebrew

If you use [Homebrew](https://brew.sh/) on macOS or Linux:

```shell
brew install editorconfig-checker
```

### 7. Arch Linux

- Install from the [extra repository](https://archlinux.org/packages/extra/x86_64/editorconfig-checker/):
  ```shell
  pacman -S editorconfig-checker
  ```
- Or install the development (VCS) package from the [AUR](https://aur.archlinux.org/packages/editorconfig-checker-git):
  ```shell
  # With your favorite AUR helper, e.g.:
  paru -S editorconfig-checker-git
  ```

### Language Specific Wrappers

We do have a couple of language specific wrappers available that you can install with your favorites language package manager.
See their respective documentation for installation and usage instructions.

- JavaScript/TypeScript: [npm package](https://www.npmjs.com/package/editorconfig-checker)
- Python: [PyPI package](https://pypi.org/project/editorconfig-checker/)
- PHP: [Composer package](https://packagist.org/packages/editorconfig-checker/editorconfig-checker)

## Usage

```txt
USAGE:
  editorconfig-checker [OPTIONS] [FILE...]

With no FILE arguments, all files tracked by git are checked. When one or
more FILE arguments are given, only those files are checked (the configured
exclude patterns still apply).

OPTIONS:
  -color
        enables printing color
  -config string
        config
  -cpuprofile string
        write cpu profile to file
  -debug
        print debugging information
  -disable-charset
        disables only the charset check
  -disable-end-of-line
        disables the end-of-line check
  -disable-indent-size
        disables only the indent-size check
  -disable-indentation
        disables the indentation check
  -disable-insert-final-newline
        disables the final newline check
  -disable-max-line-length
        disables only the max-line-length check
  -disable-trim-trailing-whitespace
        disables the trailing whitespace check
  -dry-run
        show which files would be checked
  -exclude string
        a regex which files should be excluded from checking - needs to be a valid regular expression. Combine patterns with | (pipe): -exclude "vendor|testdata"
  -f value
        specify the output format: default, codeclimate, gcc, github-actions (default default)
  -fix
        fix supported EditorConfig violations before checking
  -format value
        specify the output format: default, codeclimate, gcc, github-actions (default default)
  -h  print the help
  -help
        print the help
  -ignore-defaults
        ignore default excludes
  -init
        creates an initial configuration
  -no-color
        disables printing color
  -v  print debugging information
  -verbose
        print debugging information
  -version
        print the version number
```

If you run this tool from a repository root it will check all files which are added to the git repository and are text files. If the tool isn't able to determine a file type it will be added to be checked too.

If you run this tool from a normal directory it will check all files which are text files. If the tool isn't able to determine a file type it will be added to be checked too.

### Fixing files

Use `--fix` to apply the safe fixes supported by
editorconfig-checker before it checks the files. The fix mode currently supports
only these rules:

- `trim_trailing_whitespace = true`
- `end_of_line = lf`, `cr`, or `crlf`
- `insert_final_newline = true` or `false`

Indentation, `indent_size`, `max_line_length`, and `charset` violations remain
check-only. All non-UTF-8, invalid UTF-8, and binary-like files are skipped, as
are symbolic links and empty files. Inline disable directives are honored for
trailing whitespace, and files with `editorconfig-checker-disable-file` are
skipped, or only keep what its [rules](#excluding-rules) name. A second `--fix` run is idempotent. Changes are written through a
same-directory temporary file and replacement; this is crash-resistant and
atomic only where the operating system and filesystem provide those guarantees.
Replacing a path does not update other hard links to the original file.

### Formats

The following output formats are supported:

- **default**: Plain text, human readable output.<br/>
  ```text
  <file>:
    <startingLine>-<endLine>: <message>
  ```
- **gcc**: GCC compatible output. Useful for editors that support compiling and showing syntax errors. <br/>
  `<file>:<line>:<column>: <type>: <message>`
- **github-actions**: The format used by GitHub Actions <br/>
  `::error file=<file>,line=<startingLine>,endLine=<endingLine>::<message>`
- **codeclimate**: The [Code Climate](https://github.com/codeclimate/platform/blob/master/spec/analyzers/SPEC.md#data-types) json format used for [custom quality reports](https://docs.gitlab.com/ee/ci/testing/code_quality.html#implement-a-custom-tool) in GitLab CI
  ```json
  [
    {
      "check_name": "editorconfig-checker",
      "description": "Wrong indent style found (tabs instead of spaces)",
      "fingerprint": "e87a958a3960d60a11d4b49c563cccd2",
      "severity": "minor",
      "location": {
        "path": ".vscode/extensions.json",
        "lines": {
          "begin": 2,
          "end": 2
        }
      }
    }
  ]
  ```

## Configuration

The configuration is done via arguments or it will take the config file named `.editorconfig-checker.json`.

A sample configuration file can look like this and will be used from your current working directory if not specified via the `--config` argument:

<!-- x-release-please-start-version -->
```json
{
  "$schema": "https://raw.githubusercontent.com/editorconfig-checker/editorconfig-checker/v4.1.0/.editorconfig-checker.schema.json",
  "Verbose": false,
  "Debug": false,
  "IgnoreDefaults": false,
  "SpacesAfterTabs": false,
  "NoColor": false,
  "Exclude": [],
  "AllowedContentTypes": [],
  "PassedFiles": [],
  "Disable": {
    "EndOfLine": false,
    "Indentation": false,
    "IndentSize": false,
    "InsertFinalNewline": false,
    "TrimTrailingWhitespace": false,
    "MaxLineLength": false,
    "Charset": false
  }
}
```
<!-- x-release-please-end -->

The `$schema` property is an optional field for specifying the JSON Schema and is ignored by editorconfig-checker.

### Configuration Keys

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `Verbose` | bool | `false` | Print verbose output during checking |
| `Debug` | bool | `false` | Print debugging information |
| `IgnoreDefaults` | bool | `false` | Ignore the [default exclude patterns](#default-excludes) |
| `SpacesAfterTabs` | bool | `false` | Allow spaces after tabs in indentation (mixed indentation). When `false`, spaces following tabs are flagged as errors |
| `NoColor` | bool | `false` | Disable colored output |
| `Exclude` | string[] | `[]` | Regular expressions for files to exclude from checking |
| `AllowedContentTypes` | string[] | `[]` | Additional content types to check (added to the defaults listed below) |
| `PassedFiles` | string[] | `[]` | Explicit list of files, directories, or shell-style glob patterns (e.g. `src/*.go`) to check. When set, only these paths are checked instead of auto-discovering files from the working directory or git. Glob patterns that don't match any file are left as-is so a subsequent content-type check surfaces the missing path |
| `Version` | string | `""` | When set, the tool verifies this value matches the binary version and exits with an error if they differ. Useful for pinning a specific version in CI |
| `Disable` | object | | Selectively disable individual checks (see below) |

You can set any of the options under the `"Disable"` section to `true` to disable those particular checks.

You could also specify command line arguments, and they will get merged with the configuration file. The command line arguments have a higher precedence than the configuration.

You can create a configuration with the `init`-flag. If you specify a `config`-path it will be created there.

By default, the allowed_content_types are:

1. `text/` (matches `text/plain`, `text/html`, etc.)
1. `application/ecmascript`
1. `application/json`
1. `application/x-ndjson`
1. `application/xml`
1. `+json` (matches `application/geo+json`, etc.)
1. `+xml` (matches `application/rss+xml`, etc.)
1. `application/octet-stream`

`application/octet-stream` is needed as a fallback when no content type could be determined. You can add additional accepted content types with the `allowed_content_types` key. But the default ones don't get removed.

## Excluding

### Excluding Lines

You can exclude single lines inline. To do that you need a comment on that line that says: `editorconfig-checker-disable-line`.

```javascript
const myTemplateString = `
  first line
     wrongly indented line because it needs to be` // editorconfig-checker-disable-line
```

Alternatively, you can use `editorconfig-checker-disable-next-line` to skip the line that comes after this comment.
This modifier is present to improve readability, or because your sometimes have no other choice because of your own/language constraints.

```javascript
// editorconfig-checker-disable-next-line used because blah blah blah what ever the reason blah
const myTemplateString = `a line that is (...) longer (...) than ... usual` // or with a very long inline comment
```

Please note that using `editorconfig-checker-disable-next-line` has only an effect on the next line, so it will report if the line where you added the modifier doesn't comply.

### Excluding Blocks

To temporarily disable all checks, add a comment containing `editorconfig-checker-disable`. Re-enable with a comment containing `editorconfig-checker-enable`

```javascript
// editorconfig-checker-disable
const myTemplateString = `
  first line
     wrongly indented line because it needs to be
`
// editorconfig-checker-enable
```

### Excluding Rules

All of these comments turn every check off. To turn off only some of them, name the rules right after `editorconfig-checker-disable-line`, `editorconfig-checker-disable-next-line`, `editorconfig-checker-disable` or [`editorconfig-checker-disable-file`](#inline), each with `rule:` in front. A reason can follow.

```markdown
<!-- editorconfig-checker-disable rule:max-line-length rule:trim-trailing-whitespace because of the table -->
| Permission      | Description                                                                              |
|:----------------|:-----------------------------------------------------------------------------------------|
| Disclose Source | Source code must be made available when the licensed material is distributed             |
<!-- editorconfig-checker-enable -->
```

`editorconfig-checker-enable` turns on again what `editorconfig-checker-disable` turned off, and with rules only these.

| Rule | Check |
|------|-------|
| `rule:indentation` | Indentation, both style and size |
| `rule:indent-size` | Only the size of the indentation |
| `rule:max-line-length` | Line length |
| `rule:trim-trailing-whitespace` | Trailing whitespace |
| `rule:charset` | Charset, only for `editorconfig-checker-disable-file` |
| `rule:end-of-line` | Line endings, only for `editorconfig-checker-disable-file` |
| `rule:insert-final-newline` | Final newline, only for `editorconfig-checker-disable-file` |

A comment with any other rule is reported as an error.

### Excluding Paths

You can exclude paths from being checked in several ways:

- ignoring a file by documenting it inside the to-be-excluded file
- adding a regex matching the path to the [configuration file](#configuration)
- passing a regex matching the path as argument to `--exclude`

The `--exclude` flag accepts a single regular expression. To exclude multiple patterns, combine them using `|` (regex alternation):

```bash
editorconfig-checker --exclude "vendor|testdata|\.min\.js$"
```

In a configuration file, you can list each pattern as a separate entry in the `Exclude` array instead:

```json
{
  "Exclude": ["vendor", "testdata", "\\.min\\.js$"]
}
```

All these excludes are used in addition to the [default excludes](#default-excludes), unless you [opt out of them](#ignoring-default-excludes).

If you want to see which files would be checked without checking them you can pass the `--dry-run` flag.

Note that while `--dry-run` might output absolute paths, the regular expression you write must match the filenames using relative paths from where editorconfig-checker is used. This becomes especially relevant if you need to anchor your regular expression in order to only match files in the top level your checked directory.

Additionally, paths will be normalized to Unix style before matching against the regex list happens. As a result you don't have to write `[\\/]` to account for Windows and Unix path styles but can just use `/` instead.

#### Inline

If you want to exclude a file inline you need a comment on the first line of the file that contains: `editorconfig-checker-disable-file`

```haskell
-- editorconfig-checker-disable-file
add :: Int -> Int -> Int
add x y =
  let result = x + y -- falsy indentation would not report
  in result -- falsy indentation would not report
```

#### Default Excludes

By default, files with extensions in [binary-extensions.json](internal/config/binary-extensions.json) are excluded. Matching is case-sensitive and requires a literal dot followed by the extension at the end of the path.

The list comes from [sindresorhus/binary-extensions at commit `8317180`](https://github.com/sindresorhus/binary-extensions/tree/83171806dce9762ae24645e5b5d1344c9bfc9548) under the [MIT license](internal/config/binary-extensions.LICENSE).

The following project rules also apply unless you [ignore the default excludes](#ignoring-default-excludes).

```txt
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
```

#### Ignoring Default Excludes

`IgnoreDefaults` is `false` by default, so if you do not configure anything and pass no commandline switch, the [default excludes](#default-excludes) are respected — these paths are excluded automatically.

If you either set `IgnoreDefaults` to `true` or pass the `-ignore-defaults` commandline switch, the [default excludes](#default-excludes) will be ignored entirely.

#### Manually Excluding

##### via configuration

In your [configuration file](#configuration) you can exclude files with the `"Exclude"` key which takes an array of regular expressions.
This will get merged with the default excludes (if not [ignored](#ignoring-default-excludes)). You should remember to escape your regular expressions correctly.

A [configuration file](#configuration) which would ignore all test files and all Markdown files can look like this:

<!-- x-release-please-start-version -->
```json
{
  "$schema": "https://raw.githubusercontent.com/editorconfig-checker/editorconfig-checker/v4.1.0/.editorconfig-checker.schema.json",
  "Verbose": false,
  "IgnoreDefaults": false,
  "Exclude": ["testfiles", "\\.md$"],
  "SpacesAfterTabs": false,
  "Disable": {
    "EndOfLine": false,
    "Indentation": false,
    "IndentSize": false,
    "InsertFinalNewline": false,
    "TrimTrailingWhitespace": false,
    "MaxLineLength": false,
    "Charset": false
  }
}
```
<!-- x-release-please-end -->

##### via arguments

If you want to play around how the tool would behave you can also pass the `--exclude` argument to the binary. This will accept a regular expression as well. The argument given will be added to the excludes as defined by your [configuration file](#configuration) (respecting both its [`Exclude`](#via-configuration) and [`IgnoreDefaults`](#ignoring-default-excludes) settings).

For example: `editorconfig-checker --exclude node_modules`

## Charset Setting

Our current charset detector accurately identifies the encoding scheme for files
using the `utf-8`, `utf-8-bom`, `utf-16be`, and `utf-16le` character encodings.
We also accurately identify UTF32-encoded files (which are rarely used).

Unfortunately, our detector sometimes misidentifies non-UTF encoded files, such
as those encoded in `iso-8859-2` or `windows-1252`, as being `iso-8859-1`
encoded. And `latin1` is an alias for the `iso-8859-1` encoding scheme.

Therefore, to avoid false-positives, if the charset option is set to `latin1`,
we will accept files encoded in any encoding other than the `utf-8`,
`utf-8-bom`, `utf-16be` and `utf-16le` encodings. To understand these different
encodings visit
[Comparison of Unicode encodings](https://en.wikipedia.org/wiki/Comparison_of_Unicode_encodings).

If you want to explictly check if files are `latin1` encoded, set the charset
option to `iso-8859-1`. For more information on this encoding, visit
[here](https://en.wikipedia.org/wiki/ISO/IEC_8859-1).

If you want check if files are simple [ASCII](https://en.wikipedia.org/wiki/ASCII)
encoded, set the charset option to `ascii`.

If you want to disable charset checking entirely, set the `charset` option to
`unset`:

```sh
[dont_check_me_bro!.txt]
charset = unset
```

Here are the character encodings we attempt to identify:

```text
ascii                  big5                   cp932
cp949                  euc-jp                 euc-kr
euc-tw                 gb2312                 hz-gb-2312
ibm855                 ibm866                 iso-2022-cn
iso-2022-jp            iso-2022-kr            iso-8859-1
iso-8859-13            iso-8859-2             iso-8859-5
iso-8859-6             iso-8859-7             iso-8859-8
iso-8859-9             johab                  koi8-r
latin1                 maccyrillic            macroman
shift_jis              tis-620                utf-16
utf-16be               utf-16le               utf-32
utf-32be               utf-32le               utf-8
utf-8-bom              windows-1250           windows-1251
windows-1252           windows-1253           windows-1254
windows-1255           windows-1256           windows-1257
x-iso-10646-ucs-4-2143 x-iso-10646-ucs-4-3412
```

Note that `utf-16` is an alias for `utf-16le`, and `utf-32` is an alias for
`utf-32le`. Dashes and underscores are allowed anywhere in the names, but they
are not required, and are ignored.

We don't have specialized decoders to decode files using any of these encodings:

```text
cp932                  cp949                  euc-tw
euc-tw                 gb2312                 ibm866
iso-2022-cn            iso-2022-kr            johab
tis-620                x-iso-10646-ucs-4-2143 x-iso-10646-ucs-4-3412
```

We decode these files using the default (non-encoding aware) decoder, but
this may lead to issues, such as mis-identifying line lengths.

If a file's encoding can't be determined, we identify the encoding as `unknown`,
report the issue, and decode the file using the default decoder.

## Continuous Integration

### GitHub Actions

You can use **editorconfig-checker** in your GitHub Actions workflows to automatically check your codebase for `.editorconfig` compliance on every push or pull request.

Example workflow step:

```yaml
- name: Set up editorconfig-checker
  uses: editorconfig-checker/action-editorconfig-checker@main

- name: Run editorconfig-checker
  run: editorconfig-checker
```

See also: [action-editorconfig-checker repository](https://github.com/editorconfig-checker/action-editorconfig-checker)

### GitLab CI

The [ss-open/ci/recipes project](https://gitlab.com/ss-open/ci/recipes) offers a ready to use lint job integrating editorconfig-checker.

- Main documentation: <https://gitlab.com/ss-open/ci/recipes/-/blob/main/README.md>
- Editorconfig job specific documentation: <https://gitlab.com/ss-open/ci/recipes/-/blob/main/stages/lint/editorconfig/README.md>

### Mega-Linter

Instead of installing and configuring `editorconfig-checker` and all other linters in your project CI workflows (GitHub Actions & others), you can use [Mega-Linter](https://megalinter.io/latest/) which does all that for you with a single [assisted installation](https://megalinter.io/latest/install-assisted/).

Mega-Linter embeds [editorconfig-checker](https://megalinter.io/latest/descriptors/editorconfig_editorconfig_checker/) by default in all its [flavors](https://megalinter.io/latest/flavors/), meaning that it will be run at each commit or Pull Request to detect any issue related to `.editorconfig`.

If you want to use only `editorconfig-checker` and not the 70+ other linters, you can use the following `.mega-linter.yml` configuration file:

```yaml
ENABLE:
  - EDITORCONFIG
```

## Support

If you have any questions, suggestions, need a wrapper for a programming language or just want to chat join `#editorconfig-checker` on [Libera IRC](https://libera.chat/).
If you do not have an IRC client you can also use a [webclient](https://libera.chat/guides/clients#connecting-without-installing-anything).

## Contributing

Anyone can help to improve the project, submit a Feature Request, a bug report or even correct a spelling mistake.

The steps to contribute can be found in the [CONTRIBUTING.md](./CONTRIBUTING.md) file.

## Semantic Versioning Policy

**editorconfig-checker** adheres to [Semantic Versioning](https://semver.org/) for releases.

However, as it is a code quality tool, it's not always clear when a minor or major version bump occurs. The following rules are used to determine the version bump:

- Patch release (1.0.x -> 1.0.y)
  - Updates to output formats (error messages, logs, ...).
  - Performance improvements which doesn't affect behavior.
  - Build process changes (e.g., updating dependencies, updating `Dockerfile`, ...).
  - Reverts (reverting a previous commit).
  - Bug fixes which result in **editorconfig-checker** reporting less linting errors (removing "false-positive" linting errors).
- Minor release (1.x.0 -> 1.y.0)
  - Adding new [configuration options](#configuration), including new CLI flags.
  - Adding new [path to exclude by default](#default-excludes).
  - Adding new [output formats](#formats).
  - Supporting a new [editorconfig](https://editorconfig.org/) property (e.g: `insert_final_newline`, `indent_size`, ...).
  - Any new feature which doesn't break existing behavior.
- Major release (x.0.0 -> y.0.0)
  - Removal of a [configuration](#configuration) option.
  - Removal of an [output format](#formats).
  - Removal of a [path to exclude by default](#default-excludes).
  - Removal of support for an [editorconfig](https://editorconfig.org/) property.
  - Bug fixes, which result in **editorconfig-checker** reporting more linting errors, because the previous behavior was incorrect according to the [editorconfig specification](https://editorconfig.org/).

## Supported versions of Go

We officially support the last two releases of Go. Our published binaries will always be built using the latest available patch version of Go, and our [go.mod](go.mod) will always stays at the minor version before that. We encourage everyone to build editorconfig-checker with the highest version practical, but recognize that some users cannot upgrade to a new version of go immediately.
