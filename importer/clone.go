package importer

import "reflect"

// clone returns a deep copy of v: derived records get their own copies of the source record's
// validity and location, so that later changes to one never touch the other.
func clone[T any](v T) T {
	rv := reflect.ValueOf(&v).Elem()
	out := reflect.New(rv.Type()).Elem()
	deepCopy(out, rv)
	c, ok := out.Interface().(T)
	if !ok {
		panic("importer: clone changed the type") // cannot happen: out has the type of v
	}
	return c
}

func deepCopy(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		p := reflect.New(src.Type().Elem())
		deepCopy(p.Elem(), src.Elem())
		dst.Set(p)
	case reflect.Interface:
		if src.IsNil() {
			return
		}
		v := reflect.New(src.Elem().Type()).Elem()
		deepCopy(v, src.Elem())
		dst.Set(v)
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		s := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			deepCopy(s.Index(i), src.Index(i))
		}
		dst.Set(s)
	case reflect.Map:
		if src.IsNil() {
			return
		}
		m := reflect.MakeMapWithSize(src.Type(), src.Len())
		for _, k := range src.MapKeys() {
			v := reflect.New(src.Type().Elem()).Elem()
			deepCopy(v, src.MapIndex(k))
			m.SetMapIndex(k, v)
		}
		dst.Set(m)
	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			if dst.Field(i).CanSet() {
				deepCopy(dst.Field(i), src.Field(i))
			} else if src.Type().Field(i).IsExported() {
				dst.Field(i).Set(src.Field(i))
			}
		}
		if !dst.CanSet() {
			return
		}
		// Unexported fields (time.Time internals) are copied with the whole value first.
		if hasUnexported(src.Type()) {
			tmp := reflect.New(src.Type()).Elem()
			tmp.Set(src)
			for i := 0; i < src.NumField(); i++ {
				if tmp.Field(i).CanSet() {
					tmp.Field(i).Set(dst.Field(i))
				}
			}
			dst.Set(tmp)
		}
	default:
		dst.Set(src)
	}
}

func hasUnexported(t reflect.Type) bool {
	for i := 0; i < t.NumField(); i++ {
		if !t.Field(i).IsExported() {
			return true
		}
	}
	return false
}
