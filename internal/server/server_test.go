package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"web/index.html":   &fstest.MapFile{Data: []byte(`<html><script src="/wasm_exec.js"></script><script>fetch("/app.wasm")</script><body>EPASSWORD</body></html>`)},
		"web/wasm_exec.js": &fstest.MapFile{Data: []byte("class Go {}")},
		"web/app.wasm":     &fstest.MapFile{Data: []byte{0x00, 0x61, 0x73, 0x6d}},
	}
}

func TestWebAndWasmRoutes(t *testing.T) {
	h := NewHandler(testAssets())

	for _, path := range []string{"/", "/index.html", "/github", "/random"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "EPASSWORD") {
			t.Fatalf("GET %s = %d %q", path, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "/app.") || !strings.Contains(rec.Body.String(), ".wasm") {
			t.Fatalf("GET %s missing cache-busted wasm path: %q", path, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
			t.Fatalf("GET %s Cache-Control = %q, want no-store", path, cc)
		}
	}

	reqJS := httptest.NewRequest(http.MethodGet, "/wasm_exec.js", nil)
	recJS := httptest.NewRecorder()
	h.ServeHTTP(recJS, reqJS)
	if recJS.Code != http.StatusOK || !strings.Contains(recJS.Body.String(), "class Go") {
		t.Fatalf("GET /wasm_exec.js = %d %q", recJS.Code, recJS.Body.String())
	}

	reqWasm := httptest.NewRequest(http.MethodGet, "/app.wasm", nil)
	recWasm := httptest.NewRecorder()
	h.ServeHTTP(recWasm, reqWasm)
	if recWasm.Code != http.StatusOK || recWasm.Header().Get("Content-Type") != "application/wasm" {
		t.Fatalf("GET /app.wasm = %d ct=%q", recWasm.Code, recWasm.Header().Get("Content-Type"))
	}

	for _, notFoundPath := range []string{"/favicon.ico", "/robots.txt", "/foo.txt"} {
		req := httptest.NewRequest(http.MethodGet, notFoundPath, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", notFoundPath, rec.Code)
		}
	}
}

func TestAPIEndpoints(t *testing.T) {
	h := NewHandler(testAssets())

	req := httptest.NewRequest(http.MethodGet, "/api/github", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "Ku6$_5(La8M6m0kG" {
		t.Fatalf("GET /api/github = %d %q", rec.Code, rec.Body.String())
	}

	reqV2 := httptest.NewRequest(http.MethodGet, "/api/github?version=new", nil)
	reqV2.Header.Set("X-Epassword-Salt", "my-secret-pepper-phrase")
	recV2 := httptest.NewRecorder()
	h.ServeHTTP(recV2, reqV2)
	if recV2.Code != http.StatusOK || recV2.Body.String() != "L4@4383nIt2AnZa0" {
		t.Fatalf("GET /api/github v2 = %d %q", recV2.Code, recV2.Body.String())
	}

	body := bytes.NewBufferString(`{"input":"github","version":"old","salt":"my-secret-pepper-phrase"}`)
	reqPost := httptest.NewRequest(http.MethodPost, "/api/encrypt", body)
	reqPost.Header.Set("Content-Type", "application/json")
	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusOK {
		t.Fatalf("POST /api/encrypt = %d %s", recPost.Code, recPost.Body.String())
	}
	var payload struct {
		Password string `json:"password"`
		Mode     string `json:"mode"`
		Version  string `json:"version"`
	}
	if err := json.Unmarshal(recPost.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Password != "T($qv8XpIh!AntWs" || payload.Mode != "v2" || payload.Version != "old" {
		t.Fatalf("unexpected POST /api/encrypt payload: %+v", payload)
	}

	reqBad := httptest.NewRequest(http.MethodPost, "/api/encrypt", bytes.NewBufferString(`{"input":"   "}`))
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("blank input POST = %d, want 400", recBad.Code)
	}

	reqRand := httptest.NewRequest(http.MethodGet, "/api/random?version=new", nil)
	recRand := httptest.NewRecorder()
	h.ServeHTTP(recRand, reqRand)
	if recRand.Code != http.StatusOK || len(recRand.Body.String()) != 16 {
		t.Fatalf("GET /api/random = %d %q", recRand.Code, recRand.Body.String())
	}

	reqInfo := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	recInfo := httptest.NewRecorder()
	h.ServeHTTP(recInfo, reqInfo)
	if recInfo.Code != http.StatusOK || !strings.Contains(recInfo.Body.String(), "E-PASSWORD API") {
		t.Fatalf("GET /api/info = %d %s", recInfo.Code, recInfo.Body.String())
	}
}
