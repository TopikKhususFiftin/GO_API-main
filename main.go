package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Pelanggaran struct {
	ID     string `json:"id"`
	Jenis  string `json:"jenis"`
	Sanksi string `json:"sanksi"`
}

type server struct {
	pelanggaran []Pelanggaran
}

func (s *server) pelanggaranHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGet(w, r)
	case http.MethodPost:
		s.handlePost(w, r)
	case http.MethodDelete:
		s.handleDelete(w, r)
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if id := strings.TrimPrefix(r.URL.Path, "/pelanggaran/"); id != "" && id != "/pelanggaran" {
		s.getByID(w, id)
		return
	}
	writeJSON(w, s.pelanggaran, http.StatusOK)
}

func (s *server) handlePost(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/pelanggaran" {
		http.NotFound(w, r)
		return
	}

	var input struct {
		Jenis  string `json:"jenis"`
		Sanksi string `json:"sanksi"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	if input.Jenis == "" || input.Sanksi == "" {
		http.Error(w, "Jenis dan Sanksi harus diisi", http.StatusBadRequest)
		return
	}

	newID := strconv.Itoa(len(s.pelanggaran) + 1)
	pelanggaran := Pelanggaran{ID: newID, Jenis: input.Jenis, Sanksi: input.Sanksi}
	s.pelanggaran = append(s.pelanggaran, pelanggaran)

	writeJSON(w, pelanggaran, http.StatusCreated)
}

func (s *server) getByID(w http.ResponseWriter, id string) {
	for _, p := range s.pelanggaran {
		if p.ID == id {
			writeJSON(w, p, http.StatusOK)
			return
		}
	}
	http.Error(w, "Data tidak ditemukan", http.StatusNotFound)
}

func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/pelanggaran/")
	if id == "" || id == "/pelanggaran" || r.URL.Path == "/pelanggaran" {
		http.NotFound(w, r)
		return
	}

	for idx, p := range s.pelanggaran {
		if p.ID == id {
			s.pelanggaran = append(s.pelanggaran[:idx], s.pelanggaran[idx+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Data tidak ditemukan", http.StatusNotFound)
}

func writeJSON(w http.ResponseWriter, value interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func main() {
	srv := &server{
		pelanggaran: []Pelanggaran{
			{ID: "1", Jenis: "Tidak Pakai Helm", Sanksi: "Teguran Lisan"},
			{ID: "2", Jenis: "Merokok di Area Kerja", Sanksi: "Denda Rp100.000"},
		},
	}

	http.HandleFunc("/pelanggaran", srv.pelanggaranHandler)
	http.HandleFunc("/pelanggaran/", srv.pelanggaranHandler)

	log.Println("Server jalan di port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
