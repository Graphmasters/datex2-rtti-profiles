package datex2v3

import (
	"testing"
	"time"
)

func TestDateTime(t *testing.T) {
	for _, tc := range []struct {
		in, xml, json string
		note          bool
	}{
		{"2026-12-01T08:00:00Z", "2026-12-01T08:00:00Z", "2026-12-01T08:00:00Z", false},
		{"2026-12-01T08:00:00+01:00", "2026-12-01T08:00:00+01:00", "2026-12-01T08:00:00+01:00", false},
		{"2026-12-01T08:00:00.5+01:00", "2026-12-01T08:00:00.5+01:00", "2026-12-01T08:00:00.5+01:00", false},
		{"2026-12-01T08:00:00", "2026-12-01T08:00:00", "2026-12-01T08:00:00Z", true},
		{" 2026-12-01T08:00:00.250 ", "2026-12-01T08:00:00.25", "2026-12-01T08:00:00.25Z", true},
	} {
		var d DateTime
		if err := d.UnmarshalText([]byte(tc.in)); err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		x, err := d.MarshalText()
		if err != nil || string(x) != tc.xml {
			t.Errorf("%q: XML %q %v, want %q", tc.in, x, err, tc.xml)
		}
		j, note, err := d.JSONText()
		if err != nil || j != tc.json || (note != "") != tc.note {
			t.Errorf("%q: JSON %q %q %v, want %q", tc.in, j, note, err, tc.json)
		}
	}
	var d DateTime
	if err := d.UnmarshalText([]byte("2026-12-01")); err == nil {
		t.Error("a date is not a date-time")
	}
	if _, err := (DateTime{Time: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}).MarshalText(); err == nil {
		t.Error("year 10000 written")
	}
}

func TestMultilingualStringText(t *testing.T) {
	m := &MultilingualString{Values: []MultilingualStringValue{{Value: "Baustelle", Lang: "de"}, {Value: "Roadworks", Lang: "en"}}}
	if m.Text("en") != "Roadworks" || m.Text("fr") != "Baustelle" || (*MultilingualString)(nil).Text("de") != "" {
		t.Error("Text")
	}
	if NewMultilingualString("de", "x").Text("de") != "x" {
		t.Error("NewMultilingualString")
	}
}
