package pwgen

import (
	"fmt"

	"gabe565.com/pwgen/internal/profile"
)

// Diceware joins capitalized words with dashes and adds a digit to one of them.
func Diceware(words int) Option { return withProfile("diceware", words) }

// Words joins words with spaces.
func Words(words int) Option { return withProfile("words", words) }

// PIN generates the given number of digits.
func PIN(length int) Option { return withProfile("pin", length) }

// Alpha generates the given number of upper- and lowercase letters.
func Alpha(length int) Option { return withProfile("alpha", length) }

// AlphaNum generates the given number of upper- and lowercase letters and digits.
func AlphaNum(length int) Option { return withProfile("alphanum", length) }

// ASCII generates the given number of printable ASCII characters, including spaces.
func ASCII(length int) Option { return withProfile("ascii", length) }

// Bytes generates n random bytes, encoded as base64.
func Bytes(n int) Option { return withProfile("bytes", n) }

// Django generates a Django secret key.
func Django() Option { return withProfile("django", 0) }

// Laravel generates a Laravel app key.
func Laravel() Option { return withProfile("laravel", 0) }

// ParseProfile parses a built-in profile name, optionally followed by a colon
// and a parameter, for example "diceware:6" or "pin". If the parameter is
// omitted or 0, the profile's default is used.
//
// It returns [ErrProfileNotFound] if the name is unknown, or
// [ErrInvalidProfile] if the parameter is not valid.
//
// See https://github.com/gabe565/pwgen-go/blob/main/docs/pwgen_profiles.md for
// the available names and their defaults.
func ParseProfile(s string) (Option, error) {
	var ref profile.Ref
	if err := ref.UnmarshalText([]byte(s)); err != nil {
		return nil, fmt.Errorf("%w: %q: %w", ErrInvalidProfile, s, err)
	}

	if ref.Param == 0 {
		ref.Param = profile.Defaults()[ref.Name].Param
	}
	opt := withProfile(ref.Name, ref.Param)
	// Report errors now instead of in New
	if err := opt(&options{}); err != nil {
		return nil, err
	}
	return opt, nil
}

func withProfile(name string, param int) Option {
	return func(o *options) error {
		p, ok := profile.Defaults()[name]
		switch {
		case !ok:
			return fmt.Errorf("%w: %q", ErrProfileNotFound, name)
		case p.Param == 0 && param != 0:
			return fmt.Errorf("%w: %s does not accept a parameter", ErrInvalidProfile, name)
		case p.Param != 0 && param < 1:
			return fmt.Errorf("%w: %s parameter must be at least 1, got %d", ErrInvalidProfile, name, param)
		}
		o.template = p.Template
		o.param = param
		return nil
	}
}
