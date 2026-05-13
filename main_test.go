package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func makeServer() *server {
	return &server{
		pelanggaran: []Pelanggaran{
			{ID: "1", Jenis: "Tidak Pakai Helm", Sanksi: "Teguran Lisan"},
			{ID: "2", Jenis: "Merokok di Area Kerja", Sanksi: "Denda Rp100.000"},
		},
	}
}

func TestGetAllPelanggaran(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodGet, "/pelanggaran", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	var list []Pelanggaran
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 items, got %d", len(list))
	}
}

func TestGetByID(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodGet, "/pelanggaran/2", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	var item Pelanggaran
	if err := json.NewDecoder(res.Body).Decode(&item); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if item.ID != "2" {
		t.Fatalf("expected id 2, got %q", item.ID)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodGet, "/pelanggaran/99", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, res.Code)
	}
}

func TestPostPelanggaran(t *testing.T) {
	srv := makeServer()
	payload := `{"jenis":"Tidak Pakai Sepatu Keselamatan","sanksi":"Teguran Tertulis"}`
	req := httptest.NewRequest(http.MethodPost, "/pelanggaran", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, res.Code)
	}

	var item Pelanggaran
	if err := json.NewDecoder(res.Body).Decode(&item); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if item.ID != "3" {
		t.Fatalf("expected id 3, got %q", item.ID)
	}
	if len(srv.pelanggaran) != 3 {
		t.Fatalf("expected 3 items after post, got %d", len(srv.pelanggaran))
	}
}

func TestPostPelanggaranInvalidJSON(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodPost, "/pelanggaran", strings.NewReader("{invalid}"))
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, res.Code)
	}
}

func TestPostPelanggaranValidation(t *testing.T) {
	srv := makeServer()
	payload := `{"jenis":"","sanksi":""}`
	req := httptest.NewRequest(http.MethodPost, "/pelanggaran", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, res.Code)
	}
}

func TestDeletePelanggaran(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodDelete, "/pelanggaran/1", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, res.Code)
	}
	if len(srv.pelanggaran) != 1 {
		t.Fatalf("expected 1 item after delete, got %d", len(srv.pelanggaran))
	}
}

func TestDeletePelanggaranNotFound(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodDelete, "/pelanggaran/99", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, res.Code)
	}
}

func TestDeletePelanggaranMissingID(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodDelete, "/pelanggaran/", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, res.Code)
	}
}

func TestPostPelanggaranWrongPath(t *testing.T) {
	srv := makeServer()
	payload := `{"jenis":"Test","sanksi":"Test"}`
	req := httptest.NewRequest(http.MethodPost, "/pelanggaran/", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, res.Code)
	}
}

func TestGetAllPelanggaranTrailingSlash(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodGet, "/pelanggaran/", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	var list []Pelanggaran
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 items, got %d", len(list))
	}
}

func TestMethodNotAllowed(t *testing.T) {
	srv := makeServer()
	req := httptest.NewRequest(http.MethodPut, "/pelanggaran", nil)
	res := httptest.NewRecorder()

	srv.pelanggaranHandler(res, req)

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, res.Code)
	}
	if got := res.Header().Get("Allow"); got != "GET, POST, DELETE" {
		t.Fatalf("expected Allow header %q, got %q", "GET, POST, DELETE", got)
	}
}
