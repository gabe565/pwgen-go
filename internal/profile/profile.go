package profile

import (
	"errors"
	"strconv"
	"strings"
)

var ErrNotFound = errors.New("profile not found")

type Map map[string]Profile

func (m Map) Named() []Named {
	result := make([]Named, 0, len(m))
	for k, v := range m {
		result = append(result, Named{k, v})
	}
	return result
}

type Profile struct {
	Template string `toml:"template"`
	Param    int    `toml:"param,omitempty"`
}

type Named struct {
	Name string
	Profile
}

type Ref struct {
	Name  string
	Param int
}

func (r *Ref) MarshalText() ([]byte, error) {
	if r.Param == 0 {
		return []byte(r.Name), nil
	}
	return []byte(r.Name + ":" + strconv.Itoa(r.Param)), nil
}

func (r *Ref) UnmarshalText(text []byte) error {
	parts := strings.Split(string(text), ":")
	if len(parts) >= 1 {
		r.Name = parts[0]
		if len(parts) >= 2 && parts[1] != "" {
			parsed, err := strconv.Atoi(parts[1])
			if err != nil {
				return err
			}
			r.Param = parsed
		}
	}
	return nil
}

// DefaultRef returns the profile that is used when none is chosen.
func DefaultRef() Ref {
	return Ref{"diceware", 4}
}

// Defaults returns the built-in profiles.
func Defaults() Map {
	return Map{
		"alpha":    {"{{ alpha . }}", 32},
		"alphanum": {"{{ alphaNum . }}", 32},
		"bytes":    {"{{ bytes . }}", 32},
		"ascii":    {"{{ ascii . }}", 32},
		"diceware": {`{{ wordsWithNum . | join "-" | title }}`, 4},
		"django":   {`{{ randFromStr "abcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*(-_=+)" 50 }}`, 0},
		"laravel":  {`base64:{{ bytes 32 }}`, 0},
		"pin":      {"{{ num . }}", 6},
		"words":    {`{{ words . | join " " }}`, 4},
	}
}
