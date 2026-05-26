//go:build !solution

package main

import (
	"encoding/json"
	"flag"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Storage struct {
	mu       sync.RWMutex
	keyToURL map[string]string
	urlToKey map[string]string
}

func NewStorage() *Storage {
	return &Storage{
		urlToKey: make(map[string]string),
		keyToURL: make(map[string]string),
	}
}

type shortenRequest struct {
	URL string `json:"url"`
}
type shortenResponse struct {
	URL string `json:"url"`
	Key string `json:"key"`
}

func (s *Storage) GetOrCreate(url string) string {
	s.mu.RLock()
	if key, ok := s.urlToKey[url]; ok {
		s.mu.RUnlock()
		return key
	}
	s.mu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if key, ok := s.urlToKey[url]; ok {
		return key
	}

	var key string
	for {
		key = random()
		if _, exists := s.keyToURL[key]; !exists {
			break
		}
	}
	s.urlToKey[url] = key
	s.keyToURL[key] = url
	return key
}

func (s *Storage) GetURL(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.keyToURL[key]
	return u, ok
}

func random() string {
	const letters = "0123456789abcdef"
	const n = 10
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func shortenHandler(s *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		defer func() {
			_ = r.Body.Close()
		}()

		var req shortenRequest
		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(&req); err != nil || req.URL == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		key := s.GetOrCreate(req.URL)
		resp := shortenResponse{
			URL: req.URL,
			Key: key,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Println("encode response error:", err)
		}
	}
}

func goHandler(s *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/go/")
		url, ok := s.GetURL(key)

		switch {
		case r.Method != http.MethodGet:
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		case key == "":
			http.Error(w, "key not found", http.StatusNotFound)
			return
		case !ok:
			http.Error(w, "key not found", http.StatusNotFound)
			return
		default:
			http.Redirect(w, r, url, http.StatusFound)
		}
	}
}

func main() {
	portFlag := flag.Int("port", 8080, "port to listen on")
	storage := NewStorage()
	mux := http.NewServeMux()

	flag.Parse()
	mux.Handle("/shorten", shortenHandler(storage))
	mux.Handle("/go/", goHandler(storage))

	addr := ":" + strconv.Itoa(*portFlag)
	log.Fatal(http.ListenAndServe(addr, mux))
}
