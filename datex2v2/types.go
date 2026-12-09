package datex2v2

import (
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// DateTime is an xs:dateTime; it is the same type as in datex2v3.
type DateTime = datex2v3.DateTime

// Extension is an extension slot without typed content; it is the same type as in datex2v3.
type Extension = datex2v3.Extension

// MultilingualString is a text in one or more languages.
type MultilingualString struct {
	Values []MultilingualStringValue `d2:"d2:values>d2:value,req"`
}

// MultilingualStringValue is a text in one language.
type MultilingualStringValue struct {
	Value string `d2:",text"`
	Lang  string `d2:"lang,attr"`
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

// RawElement is an XML element kept as written.
type RawElement = d2rt.RawElement

// RawValue holds an element this package does not model.
type RawValue = d2rt.RawValue

// Unknown is embedded in the Unknown<Class> types: the xsi:type of the unknown class and its
// content beyond the declared class.
type Unknown = d2rt.Unknown

// Ext is not used by DATEX II v2, whose enumerations have no extension marker.
type Ext[T ~string] = datex2v3.Ext[T]
