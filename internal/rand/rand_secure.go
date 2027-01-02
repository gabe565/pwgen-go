//go:build !rand_insecure_for_docs

package rand

import (
	cryptoRand "crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"math/rand/v2"
)

//nolint:gochecknoglobals,gosec
var globalRand = rand.New(Source{})

func BinaryN(n int) (string, error) {
	b := make([]byte, n)
	_, err := cryptoRand.Read(b)
	return string(b), err
}

func BytesN(n int) (string, error) {
	b := make([]byte, n)
	if _, err := cryptoRand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// Source is a [rand.Source] backed by crypto/rand.
// It holds no state, so it is safe for concurrent use.
type Source struct{}

func (Source) Uint64() uint64 {
	var b [8]byte
	// Never returns an error, and crashes the program if random data is unavailable.
	_, _ = cryptoRand.Read(b[:])
	return binary.BigEndian.Uint64(b[:])
}
