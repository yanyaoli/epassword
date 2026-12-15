package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/yanyaoli/epassword/internal/crypto"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type encryptRequest struct {
	Input   string  `json:"input"`
	Version string  `json:"version"`
	Salt    *string `json:"salt"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getHeaderSalt(r *http.Request) string {
	val := r.Header.Get("X-Epassword-Salt")
	if strings.TrimSpace(val) == "" {
		return ""
	}
	return val
}

func requestScheme(r *http.Request) string {
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return strings.Split(proto, ",")[0]
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func shortHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:6])
}

// NewHandler creates the HTTP handler for the E-PASSWORD MyGo Wasm web app and REST API
// backed by the supplied fs.FS (containing web/index.html, web/wasm_exec.js, web/app.wasm).
func NewHandler(assets fs.FS) http.Handler {
	rawIndexHTML, err := fs.ReadFile(assets, "web/index.html")
	if err != nil {
		panic(fmt.Sprintf("embedded web/index.html missing: %v", err))
	}
	wasmLoader, err := fs.ReadFile(assets, "web/wasm_exec.js")
	if err != nil {
		panic(fmt.Sprintf("embedded web/wasm_exec.js missing: %v", err))
	}
	appWasm, err := fs.ReadFile(assets, "web/app.wasm")
	if err != nil {
		panic(fmt.Sprintf("embedded web/app.wasm missing: %v", err))
	}

	wasmPath := "/app." + shortHash(appWasm) + ".wasm"
	loaderPath := "/wasm_exec." + shortHash(wasmLoader) + ".js"

	indexStr := string(rawIndexHTML)
	indexStr = strings.ReplaceAll(indexStr, "/app.wasm", wasmPath)
	indexStr = strings.ReplaceAll(indexStr, "/wasm_exec.js", loaderPath)
	indexHTML := []byte(indexStr)

	mux := http.NewServeMux()

	serveBytes := func(w http.ResponseWriter, contentType string, cacheControl string, data []byte) {
		w.Header().Set("Content-Type", contentType)
		if cacheControl != "" {
			w.Header().Set("Cache-Control", cacheControl)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}

	const noStore = "no-store, no-cache, must-revalidate"
	const immutable = "public, max-age=31536000, immutable"

	mux.HandleFunc(loaderPath, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		serveBytes(w, "application/javascript; charset=utf-8", immutable, wasmLoader)
	})
	mux.HandleFunc("/wasm_exec.js", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		serveBytes(w, "application/javascript; charset=utf-8", noStore, wasmLoader)
	})

	mux.HandleFunc(wasmPath, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		serveBytes(w, "application/wasm", immutable, appWasm)
	})
	mux.HandleFunc("/app.wasm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		serveBytes(w, "application/wasm", noStore, appWasm)
	})

	// POST /api/encrypt
	mux.HandleFunc("/api/encrypt", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		var body encryptRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}

		trimmedInput := strings.TrimSpace(body.Input)
		if trimmedInput == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "input is required"})
			return
		}

		salt := getHeaderSalt(r)
		if body.Salt != nil {
			salt = *body.Salt
		}

		res, err := crypto.EncryptPassword(trimmedInput, crypto.EncryptOptions{
			Version:      crypto.ParseVersion(body.Version),
			PersonalSalt: salt,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Error encrypting input"})
			return
		}
		w.Header().Set("Cache-Control", noStore)
		writeJSON(w, http.StatusOK, res)
	})

	// GET /api/random
	mux.HandleFunc("/api/random", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		version := crypto.ParseVersion(r.URL.Query().Get("version"))
		randomPassword, err := crypto.GenerateRandomPassword(12, version)
		if err != nil {
			http.Error(w, "Error generating password", http.StatusInternalServerError)
			return
		}
		res, err := crypto.EncryptPassword(randomPassword, crypto.EncryptOptions{
			Version:      version,
			PersonalSalt: getHeaderSalt(r),
		})
		if err != nil {
			http.Error(w, "Error generating password", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", noStore)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(res.Password))
	})

	// GET /api/info and GET /api/{input}
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "API endpoint not found", http.StatusNotFound)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		input := strings.TrimPrefix(r.URL.Path, "/api/")
		if input == "" || strings.Contains(input, "/") {
			http.Error(w, "API endpoint not found", http.StatusNotFound)
			return
		}

		if input == "info" {
			scheme := requestScheme(r)
			host := r.Host
			writeJSON(w, http.StatusOK, map[string]any{
				"name":    "E-PASSWORD API",
				"version": "2.0.0-go",
				"modes": map[string]string{
					"v1": "SHA-256 (default when no personal salt is set)",
					"v2": "PBKDF2-HMAC-SHA512 (enabled automatically when personal salt is provided)",
				},
				"endpoints": map[string]string{
					"POST /api/encrypt": "Encrypt text with optional personal salt in JSON body",
					"GET /api/random":   "Generate random encrypted password",
					"GET /api/{text}":   "Encrypt specific text (optional X-Epassword-Salt header)",
					"GET /":             "MyGo Wasm Web UI",
					"GET /{text}":       "MyGo Wasm Web UI with text routing",
				},
				"examples": map[string]string{
					"random":  fmt.Sprintf("%s://%s/api/random", scheme, host),
					"encrypt": fmt.Sprintf("%s://%s/api/hello", scheme, host),
				},
			})
			return
		}

		version := crypto.ParseVersion(r.URL.Query().Get("version"))
		res, err := crypto.EncryptPassword(input, crypto.EncryptOptions{
			Version:      version,
			PersonalSalt: getHeaderSalt(r),
		})
		if err != nil {
			http.Error(w, "Error encrypting input", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", noStore)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(res.Password))
	})

	// Root, explicit index.html, and /{text} web routes
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		p := r.URL.Path
		if p == "/" || p == "/index.html" {
			serveBytes(w, "text/html; charset=utf-8", noStore, indexHTML)
			return
		}

		if p == "/api" || strings.HasPrefix(p, "/api/") {
			http.Error(w, "API endpoint not found", http.StatusNotFound)
			return
		}

		trimmed := strings.TrimPrefix(p, "/")
		if strings.Contains(trimmed, "/") ||
			strings.Contains(trimmed, ".") ||
			trimmed == "favicon.ico" ||
			trimmed == "robots.txt" {
			http.NotFound(w, r)
			return
		}

		serveBytes(w, "text/html; charset=utf-8", noStore, indexHTML)
	})

	return mux
}
