package server

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "io"
)

func NewEncryptionKey() []byte {
    b := make([]byte, 32)
    io.ReadFull(rand.Reader, b)
    return b
}

func copyStream(stream cipher.Stream, blockSize int, src io.Reader, dst io.Writer) (int, error) {
    buf := make([]byte, 32*1024)
    total := blockSize
    for {
        n, err := src.Read(buf)
        if n > 0 {
            stream.XORKeyStream(buf[:n], buf[:n])
            wn, werr := dst.Write(buf[:n])
            total += wn
            if werr != nil {
                return total, werr
            }
        }
        if err == io.EOF {
            break
        }
        if err != nil {
            return total, err
        }
    }
    return total, nil
}

func copyEncrypt(key []byte, src io.Reader, dst io.Writer) (int, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return 0, err
    }
    iv := make([]byte, block.BlockSize())
    if _, err := io.ReadFull(rand.Reader, iv); err != nil {
        return 0, err
    }
    if _, err := dst.Write(iv); err != nil {
        return 0, err
    }
    stream := cipher.NewCTR(block, iv)
    return copyStream(stream, block.BlockSize(), src, dst)
}

func copyDecrypt(key []byte, src io.Reader, dst io.Writer) (int, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return 0, err
    }
    iv := make([]byte, block.BlockSize())
    if _, err := io.ReadFull(src, iv); err != nil {
        return 0, err
    }
    stream := cipher.NewCTR(block, iv)
    return copyStream(stream, block.BlockSize(), src, dst)
}
