module github.com/editorconfig-checker/editorconfig-checker/v4 // x-release-please-major

// this version is always kept at the original release of the oldstable go version.
go 1.26.0

// but suggest a current toolchain
toolchain go1.27.5

require (
	github.com/editorconfig/editorconfig-core-go/v2 v2.6.5
	github.com/gabriel-vasile/mimetype v1.4.16
	github.com/gkampitakis/ciinfo v0.3.5
	github.com/gkampitakis/go-snaps v0.5.26
	github.com/wlynxg/chardet v1.0.5
	golang.org/x/text v0.45.0
)

require (
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/maruel/natural v1.3.0 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/sergi/go-diff v1.4.5 // indirect
	github.com/tidwall/gjson v1.21.3 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
	golang.org/x/mod v0.44.0 // indirect
	gopkg.in/ini.v1 v1.68.0 // indirect
)
