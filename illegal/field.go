//go:build !solution

package illegal

import (
	"reflect"
	"unsafe"
)

func SetPrivateField(obj interface{}, name string, value interface{}) {
	s := reflect.ValueOf(obj).Elem()
	f := s.FieldByName(name)

	v := reflect.ValueOf(value)
	if !v.Type().AssignableTo(f.Type()) {
		panic("wrong field type")
	}

	reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().Set(v)
}
