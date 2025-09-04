package api

import (
    "github.com/ARtoRiAs10/internal/server"
    "encoding/json"
    "fmt"
    "io"
    "net/http"

    "github.com/gorilla/mux"
)

type APIServer struct {
    fs *server.FileServer
}

func NewRouter(fs *server.FileServer) http.Handler {
    api := &APIServer{fs: fs}
    r := mux.NewRouter()

    r.HandleFunc("/api/files", api.listFiles).Methods("GET")
    r.HandleFunc("/api/files", api.uploadFile).Methods("POST")
    r.HandleFunc("/api/files/{key}", api.downloadFile).Methods("GET")
    r.HandleFunc("/api/files/{key}", api.deleteFile).Methods("DELETE")
    r.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }).Methods("GET")

    return r
}

func EnableCORS(h http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        h.ServeHTTP(w, r)
    })
}

// Minimal in-memory index for demo
var demoFiles = []map[string]any{}

func (a *APIServer) listFiles(w http.ResponseWriter, _ *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{"files": demoFiles})
}

func (a *APIServer) uploadFile(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseMultipartForm(100 << 20); err != nil {
        http.Error(w, "multipart parse error", http.StatusBadRequest)
        return
    }
    file, hdr, err := r.FormFile("file")
    if err != nil {
        http.Error(w, "file missing", http.StatusBadRequest)
        return
    }
    defer file.Close()

    // stream to storage
    pr, pw := io.Pipe()
    go func() {
        defer pw.Close()
        _, _ = io.Copy(pw, file)
    }()
    if err := a.fs.Store(hdr.Filename, pr); err != nil {
        http.Error(w, fmt.Sprintf("store error: %v", err), http.StatusInternalServerError)
        return
    }

    // update demo index (size is not accurate without buffering; keep 0 or compute separately)
    demoFiles = append(demoFiles, map[string]any{
        "id":   hdr.Filename,
        "name": hdr.Filename,
        "size": hdr.Size,
        "type": hdr.Header.Get("Content-Type"),
    })

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{
        "message": "ok",
        "key":     hdr.Filename,
        "size":    hdr.Size,
    })
}

func (a *APIServer) downloadFile(w http.ResponseWriter, r *http.Request) {
    key := mux.Vars(r)["key"]
    rc, err := a.fs.Get(key)
    if err != nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    defer func() {
        if c, ok := rc.(io.ReadCloser); ok {
            _ = c.Close()
        }
    }()

    w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", key))
    w.Header().Set("Content-Type", "application/octet-stream")
    _, _ = io.Copy(w, rc)
}

func (a *APIServer) deleteFile(w http.ResponseWriter, r *http.Request) {
    key := mux.Vars(r)["key"]
    if err := a.fs.Delete(a.fs.ID, key); err != nil {
        http.Error(w, "delete failed", http.StatusInternalServerError)
        return
    }
    // update index
    filtered := demoFiles[:0]
    for _, f := range demoFiles {
        if f["name"] != key {
            filtered = append(filtered, f)
        }
    }
    demoFiles = filtered

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]string{"message": "deleted"})
}
