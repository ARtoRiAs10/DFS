package main

import (
    "github.com/ARtoRiAs10/internal/server"
    "github.com/ARtoRiAs10/pkg/api"
    "flag"
    "log"
    "net/http"
)

func main() {
    tcpPort := flag.String("tcp-port", ":3000", "TCP port for file server")
    httpPort := flag.String("http-port", ":8080", "HTTP port for API server")
    listen := flag.String("listen", ":4000", "P2P listen addr (placeholder)")
    flag.Parse()

    fs, err := server.NewFileServer(server.FileServerOpts{
        ID:                "node_" + *tcpPort,
        StorageRoot:       "storage",
        PathTransformFunc: server.CASPathTransformFunc,
        EncKey:            server.NewEncryptionKey(),
        Transport:         server.NewTCPTransport(*listen), // placeholder hooks
        BootstrapNodes:    []string{},
    })
    if err != nil {
        log.Fatal(err)
    }

    go func() {
        if err := fs.Start(); err != nil {
            log.Fatal(err)
        }
    }()

    mux := api.NewRouter(fs)
    handler := api.EnableCORS(mux)
    log.Printf("HTTP API listening on %s", *httpPort)
    log.Fatal(http.ListenAndServe(*httpPort, handler))
    // log.Printf("[P2P] Connected to peer %s", addr)
    // log.Printf("[P2P] Received file %s", filename)

}
