// Package geo reads the coordinate reference systems of DATEX II v2.3 feeds and transforms
// coordinates into ETRS89 latitude and longitude, which DATEX II v3.7 uses.
//
// Supported are geographic coordinates (EPSG:4258 ETRS89, EPSG:4326 WGS84) and UTM north zones on
// ETRS89 (EPSG:25828 to 25838) and WGS84 (EPSG:32628 to 32638). ETRS89 and WGS84 differ by less
// than a metre in Europe; the package treats them as equal.
package geo

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// CRS is a coordinate reference system, identified by its EPSG code.
type CRS int

// Coordinate reference systems with a name.
const (
	ETRS89 CRS = 4258 // geographic, latitude before longitude
	WGS84  CRS = 4326 // geographic, latitude before longitude
)

var srsPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^EPSG:(\d+)$`),
	regexp.MustCompile(`^urn:ogc:def:crs:EPSG:[0-9.]*:(\d+)$`),
	regexp.MustCompile(`^https?://www\.opengis\.net/def/crs/EPSG/[0-9.]+/(\d+)$`),
	regexp.MustCompile(`^https?://www\.opengis\.net/gml/srs/epsg\.xml#(\d+)$`),
}

// ParseSRSName reads a GML srsName such as "EPSG:25832", "urn:ogc:def:crs:EPSG::25832" or
// "http://www.opengis.net/def/crs/EPSG/0/25832".
func ParseSRSName(s string) (CRS, error) {
	s = strings.TrimSpace(s)
	for _, p := range srsPatterns {
		if m := p.FindStringSubmatch(s); m != nil {
			code, err := strconv.Atoi(m[1])
			if err != nil {
				return 0, err
			}
			c := CRS(code)
			if !c.Supported() {
				return 0, fmt.Errorf("geo: unsupported coordinate reference system EPSG:%d", code)
			}
			return c, nil
		}
	}
	return 0, fmt.Errorf("geo: cannot read srsName %q", s)
}

// String returns "EPSG:<code>".
func (c CRS) String() string { return "EPSG:" + strconv.Itoa(int(c)) }

// Supported reports whether the package can transform coordinates of the system.
func (c CRS) Supported() bool { return c.Geographic() || c.zone() > 0 }

// Geographic reports whether the system has latitude and longitude axes.
func (c CRS) Geographic() bool { return c == ETRS89 || c == WGS84 }

// zone returns the UTM zone of a projected system, or 0.
func (c CRS) zone() int {
	switch {
	case c >= 25828 && c <= 25838:
		return int(c) - 25800
	case c >= 32628 && c <= 32638:
		return int(c) - 32600
	default:
		return 0
	}
}

func (c CRS) flattening() float64 {
	if c >= 32600 && c < 32700 {
		return 1 / 298.257223563 // WGS84
	}
	return 1 / 298.257222101 // GRS80
}

// ToLatLon transforms a coordinate pair given in the axis order of the system (latitude and
// longitude for geographic systems, easting and northing for UTM) into latitude and longitude.
func (c CRS) ToLatLon(a, b float64) (lat, lon float64, err error) {
	switch {
	case c.Geographic():
		lat, lon = a, b
	case c.zone() > 0:
		lat, lon = utmInverse(c.zone(), c.flattening(), stripZone(a, c.zone()), b)
	default:
		return 0, 0, fmt.Errorf("geo: unsupported coordinate reference system %s", c)
	}
	if math.IsNaN(lat) || math.IsNaN(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return 0, 0, fmt.Errorf("geo: %g %g is outside %s", a, b, c)
	}
	return lat, lon, nil
}

// stripZone removes a zone prefix from an 8-digit easting such as 32550000 in zone 32.
func stripZone(e float64, zone int) float64 {
	if p := float64(zone) * 1e6; e >= p && e < p+1e6 {
		return e - p
	}
	return e
}

const (
	semiMajor = 6378137.0
	k0        = 0.9996
	falseEast = 500000.0
)

// utmInverse is the inverse transverse Mercator projection after Krüger, with the series in the
// third flattening n to the third order; the error is far below a millimetre within a UTM zone.
func utmInverse(zone int, f, easting, northing float64) (lat, lon float64) {
	n := f / (2 - f)
	n2, n3 := n*n, n*n*n
	a := semiMajor / (1 + n) * (1 + n2/4 + n2*n2/64)
	beta := [3]float64{n/2 - 2*n2/3 + 37*n3/96, n2/48 + n3/15, 17 * n3 / 480}
	delta := [3]float64{2*n - 2*n2/3 - 2*n3, 7*n2/3 - 8*n3/5, 56 * n3 / 15}
	xi := northing / (k0 * a)
	eta := (easting - falseEast) / (k0 * a)
	xi1, eta1 := xi, eta
	for j := 1; j <= 3; j++ {
		b, x := beta[j-1], 2*float64(j)
		xi1 -= b * math.Sin(x*xi) * math.Cosh(x*eta)
		eta1 -= b * math.Cos(x*xi) * math.Sinh(x*eta)
	}
	chi := math.Asin(math.Sin(xi1) / math.Cosh(eta1))
	phi := chi
	for j := 1; j <= 3; j++ {
		phi += delta[j-1] * math.Sin(2*float64(j)*chi)
	}
	lon0 := float64(zone*6 - 183)
	return phi * 180 / math.Pi, lon0 + math.Atan2(math.Sinh(eta1), math.Cos(xi1))*180/math.Pi
}

// InGermanyArea reports whether a point lies in a generous box around Germany and its
// neighbours (latitude 45 to 57, longitude 2 to 18). The importer uses it to catch swapped axes.
func InGermanyArea(lat, lon float64) bool {
	return lat >= 45 && lat <= 57 && lon >= 2 && lon <= 18
}
