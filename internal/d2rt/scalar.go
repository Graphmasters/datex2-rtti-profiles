package d2rt

import (
	"encoding"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// setScalar parses s into v (a settable value of a scalar type).
func setScalar(v reflect.Value, s string, enum bool) error {
	if v.CanAddr() {
		if u, ok := v.Addr().Interface().(encoding.TextUnmarshaler); ok {
			return u.UnmarshalText([]byte(strings.TrimSpace(s)))
		}
	}
	switch v.Kind() {
	case reflect.String:
		if enum {
			s = strings.TrimSpace(s)
		}
		v.SetString(s)
	case reflect.Bool:
		switch strings.TrimSpace(s) {
		case "true", "1":
			v.SetBool(true)
		case "false", "0":
			v.SetBool(false)
		default:
			return fmt.Errorf("%q is not a boolean", s)
		}
	case reflect.Int, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err != nil {
			return fmt.Errorf("%q is not an integer", s)
		}
		if v.OverflowInt(n) {
			return fmt.Errorf("%q is out of range", s)
		}
		v.SetInt(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return fmt.Errorf("%q is not a number", s)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			// xs:float allows NaN and INF, but no member of a DATEX II model can use them, and
			// the encoders cannot write them.
			return fmt.Errorf("%q is not a finite number", s)
		}
		v.SetFloat(f)
	default:
		return fmt.Errorf("unsupported scalar %s", v.Type())
	}
	return nil
}

// formatScalar writes v as XML text.
func formatScalar(v reflect.Value) (string, error) {
	if m, ok := v.Interface().(encoding.TextMarshaler); ok {
		b, err := m.MarshalText()
		return string(b), err
	}
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), nil
	case reflect.Int, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Float32, reflect.Float64:
		return formatFloat(v.Float())
	default:
		return "", fmt.Errorf("unsupported scalar %s", v.Type())
	}
}

// formatFloat writes a float without exponent, as DATEX II position lists require.
func formatFloat(f float64) (string, error) {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if s == "NaN" || strings.Contains(s, "Inf") {
		return "", fmt.Errorf("%v cannot be written", f)
	}
	return s, nil
}

// empty reports whether an optional field value has nothing to write.
func empty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map:
		return v.IsNil()
	case reflect.Slice:
		return v.Len() == 0
	default:
		return v.IsZero()
	}
}
