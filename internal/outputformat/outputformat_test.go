package outputformat

import (
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
)

func TestIsValid(t *testing.T) {
	for _, f := range ValidOutputFormats {
		if !f.IsValid() {
			t.Errorf("builtin value %s was not found valid. IsValid() is broken", string(f))
		}
	}

	if OutputFormat("nonexistant value").IsValid() {
		t.Error("failed to recognize an invalid value")
	}
}

func TestGetArgumentChoiceText(t *testing.T) {
	snaps.MatchSnapshot(t, GetArgumentChoiceText())
}

func TestMarshalling(t *testing.T) {
	for _, f := range ValidOutputFormats {
		// converting the builtin output formats to text must work
		m, marshalerror := f.MarshalText()
		if marshalerror != nil {
			t.Error(marshalerror)
		}

		var u OutputFormat
		unmarshalerror := u.UnmarshalText(m)
		if unmarshalerror != nil {
			t.Error(unmarshalerror)
		}

		if f != u {
			t.Errorf("marshaling and then unmarshalling of format %s failed to survive the roundtrip", f)
		}
	}
}

func TestMarshallingBrokenInputFails(t *testing.T) {
	broken := OutputFormat("invalid")
	_, err := broken.MarshalText()
	if err == nil {
		t.Error("marshaling did not recognize an invalid value and marshaled it anyway")
	}
}
func TestUnmarshallingBrokenInputFails(t *testing.T) {
	var broken OutputFormat
	err := broken.UnmarshalText([]byte("invalid"))
	if err == nil {
		t.Error("unmarshaling did not recognize an invalid value and unmarshaled it anyway")
	}
}

func TestUnmarshallingEmptyFormat(t *testing.T) {
	var working OutputFormat
	err := working.UnmarshalText([]byte(""))
	if err != nil {
		t.Errorf("unmarshalling an empty string failed: %v", err)
	}
	if working != "" {
		t.Errorf("unmarshalling an empty string set the output format to %q, but it has to stay unset", working)
	}
	if _, err := working.MarshalText(); err != nil {
		t.Errorf("marshaling an unset output format failed: %v", err)
	}
}
