package error

import (
	"encoding/xml"
	"fmt"
	"strings"

	// x-release-please-start-major
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/config"
	"github.com/editorconfig-checker/editorconfig-checker/v4/internal/files"
	// x-release-please-end
)

type junitSuite struct {
	XMLName  xml.Name    `xml:"testsuite"`
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Cases    []junitCase `xml:"testcase"`
}

type junitCase struct {
	ClassName string `xml:"classname,attr"`
	Name      string `xml:"name,attr"`
	File      string `xml:"file,attr"`
	Failure   string `xml:"failure,omitempty"`
}

func printErrorsAsJUnit(results []ValidationErrors, cfg config.Config) {
	suite := junitSuite{Name: "editorconfig-checker", Tests: len(results)}
	for _, result := range results {
		path, err := files.GetRelativePath(result.FilePath)
		if err != nil {
			path = result.FilePath
		}

		tc := junitCase{ClassName: suite.Name, Name: path, File: path}
		if len(result.Errors) > 0 {
			suite.Failures++
			var details strings.Builder
			for _, issue := range ConsolidateErrors(result.Errors, cfg) {
				if issue.LineNumber != -1 {
					fmt.Fprint(&details, issue.LineNumber)
					if issue.AdditionalIdenticalErrorCount > 0 {
						fmt.Fprintf(&details, "-%d", issue.LineNumber+issue.AdditionalIdenticalErrorCount)
					}
					details.WriteString(": ")
				}
				fmt.Fprintln(&details, issue.Message)
			}
			tc.Failure = details.String()
		}
		suite.Cases = append(suite.Cases, tc)
	}

	report, err := xml.MarshalIndent(suite, "", "  ")
	if err != nil {
		cfg.Logger.Error("Error creating JUnit XML: %s", err)
		return
	}
	cfg.Logger.Output("%s", report)
}
