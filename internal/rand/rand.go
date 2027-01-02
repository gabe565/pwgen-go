package rand

import "strings"

func IntN(n int) int {
	return globalRand.IntN(n)
}

// IntRange returns a random integer in the half-open interval [start, end).
// It panics if end <= start.
func IntRange(start, end int) int {
	return globalRand.IntN(end-start) + start
}

func ShuffleSlice[T any](s []T) []T {
	globalRand.Shuffle(len(s), func(i, j int) {
		s[i], s[j] = s[j], s[i]
	})
	return s
}

func Numeric(n int) string {
	return FromString("0123456789", n)
}

func Alpha(n int) string {
	return FromString("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz", n)
}

func AlphaNum(n int) string {
	return FromString("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz", n)
}

func ASCII(n int) string {
	const minByte, maxByte = ' ', '~'
	var s strings.Builder
	s.Grow(n)
	for range n {
		//nolint:gosec // The bytes are restricted to ASCII printable characters
		s.WriteByte(byte(globalRand.IntN(maxByte+1-minByte) + minByte))
	}
	return s.String()
}

func FromString(letters string, n int) string {
	var s strings.Builder
	s.Grow(n)
	for range n {
		s.WriteByte(letters[globalRand.IntN(len(letters))])
	}
	return s.String()
}
