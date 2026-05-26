//go:build !solution

package reversemap

import "reflect"

func ReverseMap(m interface{}) interface{} {
	v := reflect.ValueOf(m)
	if v.Kind() != reflect.Map {
		panic("not a map")
	}

	t := v.Type()
	resType := reflect.MapOf(t.Elem(), t.Key())
	res := reflect.MakeMapWithSize(resType, v.Len())

	it := v.MapRange()
	for it.Next() {
		res.SetMapIndex(it.Value(), it.Key())
	}

	return res.Interface()
}
