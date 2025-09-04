package server

import (
    "crypto/sha1"
    "encoding/hex"
    "errors"
    "io"
    "log"
    "os"
    "path/filepath"
    "strings"
)

type PathTransformFunc func(string) PathKey

type PathKey struct {
    PathName string
    Filename string
}

func (p PathKey) FirstPathName() string {
    parts := strings.Split(p.PathName, "/")
    if len(parts) == 0 {
        return ""
    }
    return parts[0]
}

func (p PathKey) FullPath() string {
    return filepath.ToSlash(filepath.Join(p.PathName, p.Filename))
}

type StoreOpts struct {
    Root              string
    PathTransformFunc PathTransformFunc
}

type Store struct {
    StoreOpts
}

func NewStore(opts StoreOpts) *Store {
    if opts.PathTransformFunc == nil {
        opts.PathTransformFunc = DefaultPathTransformFunc
    }
    if opts.Root == "" {
        opts.Root = "storage"
    }
    return &Store{StoreOpts: opts}
}

func (s *Store) Has(id, key string) bool {
    pk := s.PathTransformFunc(key)
    full := filepath.Join(s.Root, id, pk.FullPath())
    _, err := os.Stat(full)
    return !errors.Is(err, os.ErrNotExist)
}

func (s *Store) Delete(id, key string) error {
    pk := s.PathTransformFunc(key)
    root := filepath.Join(s.Root, id, pk.FirstPathName())
    defer log.Printf("deleted [%s] from disk", pk.Filename)
    return os.RemoveAll(root)
}

func (s *Store) openForWrite(id, key string) (*os.File, error) {
    pk := s.PathTransformFunc(key)
    dir := filepath.Join(s.Root, id, pk.PathName)
    if err := os.MkdirAll(dir, 0o755); err != nil {
        return nil, err
    }
    full := filepath.Join(s.Root, id, pk.FullPath())
    return os.Create(full)
}

func (s *Store) Write(id, key string, r io.Reader) (int64, error) {
    f, err := s.openForWrite(id, key)
    if err != nil {
        return 0, err
    }
    defer f.Close()
    return io.Copy(f, r)
}

func (s *Store) WriteDecrypt(encKey []byte, id, key string, r io.Reader) (int64, error) {
    f, err := s.openForWrite(id, key)
    if err != nil {
        return 0, err
    }
    defer f.Close()

    // use crypto.go's copyDecrypt which returns (int, error)
    n, err := copyDecrypt(encKey, r, f)
    return int64(n), err
}

func (s *Store) Read(id, key string) (int64, io.ReadCloser, error) {
    pk := s.PathTransformFunc(key)
    full := filepath.Join(s.Root, id, pk.FullPath())
    f, err := os.Open(full)
    if err != nil {
        return 0, nil, err
    }
    fi, err := f.Stat()
    if err != nil {
        f.Close()
        return 0, nil, err
    }
    return fi.Size(), f, nil
}

func CASPathTransformFunc(key string) PathKey {
    sum := sha1.Sum([]byte(key))
    hexStr := hex.EncodeToString(sum[:])
    block := 5
    var parts []string
    for i := 0; i+block <= len(hexStr); i += block {
        parts = append(parts, hexStr[i:i+block])
    }
    return PathKey{
        PathName: strings.Join(parts, "/"),
        Filename: hexStr,
    }
}

func DefaultPathTransformFunc(key string) PathKey {
    return PathKey{PathName: key, Filename: key}
}
