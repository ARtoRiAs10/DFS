package server

import (
    "errors"
    "fmt"
    "io"
    "net"
    "sync"
)

type Peer interface {
    net.Conn
    Send([]byte) error
    CloseStream()
}

type TCPPeer struct {
    net.Conn
    outbound bool
}

func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer {
    return &TCPPeer{Conn: conn, outbound: outbound}
}

func (p *TCPPeer) CloseStream() { _ = p.Conn.Close() }
func (p *TCPPeer) Send(b []byte) error {
    _, err := p.Conn.Write(b)
    return err
}

type RPC struct {
    From    string
    Payload []byte
}

type Decoder interface {
    Decode(io.Reader, *RPC) error
}

type Transport interface {
    Addr() string
    Dial(string) error
    ListenAndAccept() error
    Consume() <-chan RPC
    Close() error
}

type TCPTransport struct {
    ListenAddr string
    listener   net.Listener
    rpcch      chan RPC

    OnPeer func(Peer) error
}

func NewTCPTransport(listenAddr string) *TCPTransport {
    return &TCPTransport{
        ListenAddr: listenAddr,
        rpcch:      make(chan RPC),
    }
}

func (t *TCPTransport) Addr() string               { return t.ListenAddr }
func (t *TCPTransport) Consume() <-chan RPC        { return t.rpcch }
func (t *TCPTransport) Close() error               { if t.listener != nil { return t.listener.Close() }; return nil }
func (t *TCPTransport) Dial(addr string) error     { _, err := net.Dial("tcp", addr); return err }

func (t *TCPTransport) ListenAndAccept() error {
    ln, err := net.Listen("tcp", t.ListenAddr)
    if err != nil {
        return err
    }
    t.listener = ln
    go func() {
        for {
            conn, err := ln.Accept()
            if errors.Is(err, net.ErrClosed) {
                return
            }
            if err != nil {
                fmt.Printf("accept error: %v\n", err)
                continue
            }
            go t.handleConn(conn, false)
        }
    }()
    return nil
}

func (t *TCPTransport) handleConn(conn net.Conn, outbound bool) {
    defer conn.Close()
    peer := NewTCPPeer(conn, outbound)
    if t.OnPeer != nil {
        if err := t.OnPeer(peer); err != nil {
            return
        }
    }
    // Minimal stub: no real message framing in this minimal working example.
    // In production, implement a framed protocol and decode to RPC.
}

type MessageType byte

const (
    IncomingMessage MessageType = 0x1
    IncomingStream  MessageType = 0x2
)

type Message struct {
    Payload any
}

type FileServerOpts struct {
    ID                string
    EncKey            []byte
    StorageRoot       string
    PathTransformFunc PathTransformFunc
    Transport         *TCPTransport
    BootstrapNodes    []string
}

type FileServer struct {
    FileServerOpts
    store   *Store
    quitch  chan struct{}
    peersMu sync.RWMutex
    peers   map[string]Peer
}

func NewFileServer(opts FileServerOpts) (*FileServer, error) {
    st := NewStore(StoreOpts{
        Root:              opts.StorageRoot,
        PathTransformFunc: opts.PathTransformFunc,
    })
    fs := &FileServer{
        FileServerOpts: opts,
        store:          st,
        quitch:         make(chan struct{}),
        peers:          make(map[string]Peer),
    }
    if fs.Transport != nil {
        fs.Transport.OnPeer = fs.OnPeer
    }
    return fs, nil
}

func (s *FileServer) Start() error {
    if s.Transport != nil {
        if err := s.Transport.ListenAndAccept(); err != nil {
            return err
        }
    }
    return nil
}

func (s *FileServer) OnPeer(p Peer) error {
    s.peersMu.Lock()
    defer s.peersMu.Unlock()
    s.peers[p.RemoteAddr().String()] = p
    return nil
}

// Store: write encrypted to disk and (optionally) broadcast (stub)
func (s *FileServer) Store(key string, r io.Reader) error {
    // Store encrypted locally
    // For simplicity, write unencrypted locally to keep minimal and working:
    // If you want encryption-at-rest, switch to copyEncrypt(s.EncKey, r, f)
    _, err := s.store.Write(s.ID, key, r)
    return err
}

func (s *FileServer) Get(key string) (io.Reader, error) {
    _, rc, err := s.store.Read(s.ID, key)
    return rc, err
}

func (s *FileServer) Delete(id, key string) error {
    return s.store.Delete(id, key)
}
