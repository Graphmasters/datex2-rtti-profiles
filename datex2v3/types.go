package datex2v3

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// Ext is an enumeration value. Extended carries the value of a Level B extension when Value is
// the extension marker (the literal "_extended", "extendedG" in JSON). The zero value means
// "absent".
type Ext[T ~string] struct {
	Value    T      `d2:",text,enum,json=value"`
	Extended string `d2:"_extendedValue,attr,json=extendedValueG"`
}

// E returns the enumeration value v.
func E[T ~string](v T) Ext[T] { return Ext[T]{Value: v} }

// Ptr returns a pointer to v, for optional fields.
func Ptr[T any](v T) *T { return &v }

// DateTime is an xs:dateTime. The time keeps the offset it was written with. NoOffset records
// that the input had none; such a time is read as UTC and written without an offset to XML, but
// with "Z" to JSON, whose date-time format needs an offset.
type DateTime struct {
	Time     time.Time
	NoOffset bool
}

// NewDateTime returns t as a DateTime.
func NewDateTime(t time.Time) DateTime { return DateTime{Time: t} }

var noOffsetLayouts = []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05"}

// UnmarshalText parses an xs:dateTime.
func (d *DateTime) UnmarshalText(b []byte) error {
	s := strings.TrimSpace(string(b))
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		*d = DateTime{Time: t}
		return nil
	}
	for _, l := range noOffsetLayouts {
		if t, err := time.Parse(l, s); err == nil {
			*d = DateTime{Time: t, NoOffset: true}
			return nil
		}
	}
	return fmt.Errorf("%q is not a date-time", s)
}

// MarshalText writes the date-time in RFC 3339 form. Years outside 0000–9999 cannot be written.
func (d DateTime) MarshalText() ([]byte, error) {
	if d.NoOffset {
		if y := d.Time.Year(); y < 0 || y > 9999 {
			return nil, fmt.Errorf("year %d cannot be written as xs:dateTime", y)
		}
		return []byte(d.Time.Format(noOffsetLayouts[0])), nil
	}
	return d.Time.MarshalText() // RFC 3339 with fractional seconds as needed
}

// JSONText writes the date-time for JSON, whose date-time format needs an offset: a time
// without offset is written as UTC, and the note says so.
func (d DateTime) JSONText() (text, note string, err error) {
	if !d.NoOffset {
		b, merr := d.MarshalText()
		return string(b), "", merr
	}
	b, err := DateTime{Time: d.Time.UTC()}.MarshalText()
	return string(b), "time without offset written as UTC", err
}

// IsZero reports whether the date-time is unset.
func (d DateTime) IsZero() bool { return d.Time.IsZero() }

// MultilingualString is a text in one or more languages.
type MultilingualString struct {
	Values []MultilingualStringValue `d2:"com:values>com:value,json=values,req"`
}

// MultilingualStringValue is a text in one language.
type MultilingualStringValue struct {
	Value string `d2:",text,json=value"`
	Lang  string `d2:"lang,attr"`
}

// NewMultilingualString returns a text in one language.
func NewMultilingualString(lang, text string) *MultilingualString {
	return &MultilingualString{Values: []MultilingualStringValue{{Value: text, Lang: lang}}}
}

// Text returns the text in lang, or the first text if there is none in lang.
func (m *MultilingualString) Text(lang string) string {
	if m == nil || len(m.Values) == 0 {
		return ""
	}
	for _, v := range m.Values {
		if v.Lang == lang {
			return v.Value
		}
	}
	return m.Values[0].Value
}

// Extension is an extension slot without typed content. The decoders fill the form they read. When
// both forms are set, they hold the same content: each encoder writes its own form, and neither
// reports the other as dropped.
type Extension struct {
	// Any holds the XML extension elements.
	Any []RawElement `d2:",any"`
	// AnyJSON holds the JSON extension properties.
	AnyJSON map[string]json.RawMessage `d2:",anyjson"`
}

// RawElement is an XML element kept as written.
type RawElement = d2rt.RawElement

// RawValue holds an element of a namespace this package does not generate, in the form it was
// decoded from (XML or JSON).
type RawValue = d2rt.RawValue

// Unknown is embedded in the Unknown<Class> types: the xsi:type or JSON key of the unknown
// class and its content beyond the declared class.
type Unknown = d2rt.Unknown
