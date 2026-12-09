package geo

import (
	"math"
	"testing"
)

// Reference values computed with PROJ (pyproj 3.6.1, EPSG:4258 to the UTM system), outside the
// test run.
var references = []struct {
	crs      CRS
	e, n     float64
	lat, lon float64
}{
	{25832, 549829.8579, 5803100.3376, 52.3759, 9.732},
	{25832, 361180.8380, 5707325.6531, 51.5, 7.0},
	{25832, 566253.4558, 5933921.4209, 53.55, 10.0},
	{25832, 635304.5599, 5273413.1725, 47.6, 10.8},
	{25832, 454999.9466, 6072760.6186, 54.8, 8.3},
	{25832, 294071.0811, 5765288.2547, 52.0, 6.0},
	{25832, 829720.2076, 5660345.2773, 51.0, 13.7},
	{25833, 141514.7824, 5815917.2670, 52.3759, 9.732},
	{25833, -54892.2674, 5735834.4671, 51.5, 7.0},
	{25833, 168851.5652, 5945091.4578, 53.55, 10.0},
	{25833, 184310.1906, 5280395.1886, 47.6, 10.8},
	{25833, 69612.2039, 6093137.9296, 54.8, 8.3},
	{25833, -117232.7445, 5799377.9612, 52.0, 6.0},
	{25833, 408781.1415, 5650629.1759, 51.0, 13.7},
}

// metres returns the distance of two nearby points in metres.
func metres(lat1, lon1, lat2, lon2 float64) float64 {
	dy := (lat2 - lat1) * 111320
	dx := (lon2 - lon1) * 111320 * math.Cos(lat1*math.Pi/180)
	return math.Hypot(dx, dy)
}

func TestUTMInverse(t *testing.T) {
	for _, r := range references {
		lat, lon, err := r.crs.ToLatLon(r.e, r.n)
		if err != nil {
			t.Fatal(err)
		}
		if d := metres(lat, lon, r.lat, r.lon); d > 0.001 {
			t.Errorf("%s %.4f %.4f: got %.8f %.8f, want %.8f %.8f (%.4f m off)", r.crs, r.e, r.n, lat, lon, r.lat, r.lon, d)
		}
	}
}

func TestZonePrefix(t *testing.T) {
	lat, lon, err := CRS(25832).ToLatLon(32549829.8579, 5803100.3376)
	if err != nil || metres(lat, lon, 52.3759, 9.732) > 0.001 {
		t.Errorf("got %v %v %v", lat, lon, err)
	}
}

func TestParseSRSName(t *testing.T) {
	for _, s := range []string{"EPSG:25832", "urn:ogc:def:crs:EPSG::25832", "urn:ogc:def:crs:EPSG:6.6:25832",
		"http://www.opengis.net/def/crs/EPSG/0/25832", "http://www.opengis.net/gml/srs/epsg.xml#25832", " EPSG:25832 "} {
		c, err := ParseSRSName(s)
		if err != nil || c != 25832 {
			t.Errorf("%q: %v %v", s, c, err)
		}
	}
	for _, s := range []string{"", "EPSG:31467", "ETRS89 EPSG 25832", "EPSG:x"} {
		if _, err := ParseSRSName(s); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
	if c, err := ParseSRSName("EPSG:4326"); err != nil || !c.Geographic() {
		t.Errorf("4326: %v %v", c, err)
	}
}

func TestGeographic(t *testing.T) {
	lat, lon, err := WGS84.ToLatLon(52.1, 9.2)
	if err != nil || lat != 52.1 || lon != 9.2 {
		t.Errorf("got %v %v %v", lat, lon, err)
	}
	if _, _, err := WGS84.ToLatLon(152.1, 9.2); err == nil {
		t.Error("latitude 152.1 accepted")
	}
	if !InGermanyArea(52.1, 9.2) || InGermanyArea(9.2, 52.1) {
		t.Error("InGermanyArea")
	}
}
