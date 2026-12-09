package importer

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
	"github.com/Graphmasters/datex2-rtti-profiles/geo"
	"github.com/Graphmasters/datex2-rtti-profiles/internal/d2rt"
)

// rawPosListRules read the line of a feed that writes the coordinate pairs of a line as the text of
// a raw element in linearExtension, outside the schema (flag linear-extension-pos-list). Without
// the flag the rules do nothing, and the raw element is reported as dropped extension content.
func rawPosListRules(m *d2rt.Mapper) {
	m.Rule(datex2v2.LinearExtension{}, d2rt.MapRule{Raw: readsRawPosList})
	m.Rule(datex2v2.Linear{}, d2rt.MapRule{After: rawPosList})
}

// rawPosListElement returns the element that flag linear-extension-pos-list names.
func rawPosListElement(run *Run) (xml.Name, bool) {
	f, ok := run.Flag(FlagLinearExtensionPosList)
	if !ok {
		return xml.Name{}, false
	}
	rf, ok := f.(RawPosListFlag)
	return rf.Element, ok
}

// readsRawPosList reports whether rawPosList reads a raw element of linearExtension.
func readsRawPosList(c *d2rt.MapCtx, e d2rt.RawElement) bool {
	name, ok := rawPosListElement(runOf(c))
	return ok && e.Name == name
}

// rawPosList sets the line of a location from the coordinate list in its linearExtension.
func rawPosList(c *d2rt.MapCtx, src, dst reflect.Value) {
	name, ok := rawPosListElement(runOf(c))
	l := as[*datex2v2.Linear](src)
	if !ok || l.LinearExtension == nil {
		return
	}
	var els []d2rt.RawElement
	for _, e := range l.LinearExtension.Any {
		if e.Name == name {
			els = append(els, e)
		}
	}
	if len(els) == 0 {
		return
	}
	c.Push("linearExtension/" + name.Local)
	defer c.Pop()
	if len(els) > 1 {
		issuef(c, d2rt.CodeCardinality, diag.Warning, "%d %s elements hold a coordinate list; the first is read", len(els), name.Local)
	}
	d := as[datex2v3.LinearLocationG](dst).LinearLocationBase()
	if d.GmlLineString != nil {
		issuef(c, d2rt.CodeDroppedExtension, diag.Warning, "coordinate list dropped: the location has a gmlLineString of the schema")
		return
	}
	text, err := rawText(els[0])
	if err != nil {
		issuef(c, CodeCoordinates, diag.Error, "%s: %v", name.Local, err)
		return
	}
	posList, ok := latLonPosList(c, "coordinate list", text, nil)
	if !ok {
		return
	}
	d.GmlLineString = &datex2v3.GmlLineString{PosList: posList, SrsName: datex2v3.Ptr(geo.WGS84.String())}
	issuef(c, CodeFlagApplied, diag.Info, "flag %s: the line is read from the coordinate list", FlagLinearExtensionPosList)
}

// rawText returns the text of a raw element that has no child elements.
func rawText(e d2rt.RawElement) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(e.XML))
	var b strings.Builder
	depth := 0
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return b.String(), nil
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth > 1 {
				return "", fmt.Errorf("child element %s; want text only", t.Name.Local)
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			b.Write(t)
		}
	}
}
