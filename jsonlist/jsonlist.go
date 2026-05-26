//go:build !solution

package jsonlist

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
)

func Marshal(w io.Writer, slice interface{}) error {
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: reflect.TypeOf(slice)}
	}
	n := v.Len()
	for i := 0; i < n; i++ {
		b, err := json.Marshal(v.Index(i).Interface())
		if err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
		if i+1 < n {
			if _, err := w.Write([]byte(" ")); err != nil {
				return err
			}
		}
	}
	return nil
}

func Unmarshal(r io.Reader, slice interface{}) error {
	t := reflect.TypeOf(slice)
	if t.Kind() != reflect.Ptr {
		return &json.UnsupportedTypeError{Type: t}
	}

	v := reflect.ValueOf(slice).Elem()
	if v.Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: reflect.TypeOf(slice)}
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	v.Set(reflect.MakeSlice(v.Type(), 0, 0))
	elemType := v.Type().Elem()

	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		elemPtr := reflect.New(elemType)

		if elemType.Kind() == reflect.Interface {
			var any interface{}
			if err := json.Unmarshal(raw, &any); err != nil {
				return err
			}
			elemPtr.Elem().Set(reflect.ValueOf(any))
		} else {
			if err := json.Unmarshal(raw, elemPtr.Interface()); err != nil {
				return err
			}
		}

		v.Set(reflect.Append(v, elemPtr.Elem()))
	}

	return nil
}
