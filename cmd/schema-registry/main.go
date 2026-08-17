package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/cotishq/eventmesh/internal/schema"
)

var (
	addr     = flag.String("addr", ":8080", "HTTP listen address")
	dataFile = flag.String("data-file", "schemas.json", "file to persist registered schemas to")
)

type store struct {
	mu      sync.RWMutex
	schemas map[string]*schema.Schema
	path    string
}

func newStore(path string) *store {
	s := &store{schemas: make(map[string]*schema.Schema), path: path}
	s.load()
	return s
}

func (s *store) load() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return // no existing file yet, start empty
	}
	var schemas map[string]*schema.Schema
	if err := json.Unmarshal(data, &schemas); err != nil {
		log.Printf("warning: failed to load %s: %v", s.path, err)
		return
	}
	s.schemas = schemas
}

func (s *store) persist() error {
	data, err := json.MarshalIndent(s.schemas, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *store) put(sch *schema.Schema) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.schemas[sch.EventType] = sch
	return s.persist()
}

func (s *store) get(eventType string) (*schema.Schema, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sch, ok := s.schemas[eventType]
	return sch, ok
}

func (s *store) list() []*schema.Schema {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*schema.Schema, 0, len(s.schemas))
	for _, sch := range s.schemas {
		out = append(out, sch)
	}
	return out
}

func main() {
	flag.Parse()
	s := newStore(*dataFile)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /schemas", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.list())
	})

	mux.HandleFunc("POST /schemas", func(w http.ResponseWriter, r *http.Request) {
		var sch schema.Schema
		if err := json.NewDecoder(r.Body).Decode(&sch); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if sch.EventType == "" {
			writeError(w, http.StatusBadRequest, errString("event_type is required"))
			return
		}
		if err := s.put(&sch); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		log.Printf("registered schema for %q (v%d)", sch.EventType, sch.Version)
		writeJSON(w, http.StatusCreated, sch)
	})

	mux.HandleFunc("GET /schemas/{type}", func(w http.ResponseWriter, r *http.Request) {
		eventType := r.PathValue("type")
		sch, ok := s.get(eventType)
		if !ok {
			writeError(w, http.StatusNotFound, errString("no schema registered for "+eventType))
			return
		}
		writeJSON(w, http.StatusOK, sch)
	})

	mux.HandleFunc("POST /validate/{type}", func(w http.ResponseWriter, r *http.Request) {
		eventType := r.PathValue("type")
		sch, ok := s.get(eventType)
		if !ok {
			// unknown event types pass through unvalidated — the registry
			// doesn't gate what new services can emit, only what they've
			// chosen to register a contract for.
			writeJSON(w, http.StatusOK, map[string]any{"valid": true, "reason": "no schema registered"})
			return
		}

		body, err := readAll(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := sch.Validate(body); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"valid": false, "reason": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"valid": true})
	})

	log.Printf("schema-registry listening at %s (data file: %s)", *addr, *dataFile)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

type errString string

func (e errString) Error() string { return string(e) }

func readAll(r *http.Request) (json.RawMessage, error) {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	return raw, nil
}
