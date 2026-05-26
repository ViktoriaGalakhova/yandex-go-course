//go:build !solution

package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
)

func MakeHandler(service interface{}) http.Handler {
	sv := reflect.ValueOf(service)
	st := sv.Type()
	mux := http.NewServeMux()

	for i := 0; i < st.NumMethod(); i++ {
		m := st.Method(i)
		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 2 {
			continue
		}

		methodVal := sv.Method(i)
		reqType := mt.In(2)

		h := func(mv reflect.Value, rt reflect.Type) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					w.WriteHeader(http.StatusMethodNotAllowed)
					return
				}

				reqPtr := reflect.New(rt.Elem())
				if err := json.NewDecoder(r.Body).Decode(reqPtr.Interface()); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}

				out := mv.Call([]reflect.Value{reflect.ValueOf(r.Context()), reqPtr})

				if !out[1].IsNil() {
					err := out[1].Interface().(error)
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				if out[0].IsNil() {
					w.WriteHeader(http.StatusOK)
					return
				}

				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(out[0].Interface())
			}
		}(methodVal, reqType)

		mux.Handle("/"+m.Name, h)
	}

	return mux
}

func Call(ctx context.Context, endpoint string, method string, req, rsp interface{}) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}

	url := endpoint + "/" + method
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		if len(b) == 0 {
			return fmt.Errorf(resp.Status)
		}
		return fmt.Errorf(string(bytes.TrimSpace(b)))
	}

	if rsp == nil {
		return nil
	}

	return json.NewDecoder(resp.Body).Decode(rsp)
}
