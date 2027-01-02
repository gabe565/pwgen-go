package pwgen

import (
	"testing"

	"gabe565.com/pwgen/internal/profile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfiles(t *testing.T) {
	tests := []struct {
		name string
		opt  Option
		want string
	}{
		{"diceware", Diceware(1), `^[A-Z][A-Za-z-]*\d$`},
		{"words", Words(1), `^[a-z-]+$`},
		{"pin", PIN(4), `^\d{4}$`},
		{"alpha", Alpha(5), `^[A-Za-z]{5}$`},
		{"alphanum", AlphaNum(6), `^[A-Za-z0-9]{6}$`},
		{"ascii", ASCII(7), `^[ -~]{7}$`},
		{"bytes", Bytes(3), `^[A-Za-z0-9+/]{4}$`},
		{"django", Django(), `^[a-z0-9!@#$%^&*(\-_=+)]{50}$`},
		{"laravel", Laravel(), `^base64:[A-Za-z0-9+/]{43}=$`},
	}

	seen := make(map[string]struct{}, len(tests))
	for _, tt := range tests {
		seen[tt.name] = struct{}{}
		t.Run(tt.name, func(t *testing.T) {
			g, err := New(tt.opt)
			require.NoError(t, err)
			got, err := g.Generate()
			require.NoError(t, err)
			assert.Regexp(t, tt.want, got)
		})
	}

	for name := range profile.Defaults() {
		assert.Contains(t, seen, name, "built-in profile has no function")
	}
}

func TestParseProfile(t *testing.T) {
	tests := []struct {
		input     string
		wantParam int
		wantErr   error
	}{
		{"diceware", 4, nil},
		{"diceware:6", 6, nil},
		{"pin:0", 6, nil},
		{"laravel", 0, nil},
		{"laravel:5", 0, ErrInvalidProfile},
		{"pin:abc", 0, ErrInvalidProfile},
		{"pin:-1", 0, ErrInvalidProfile},
		{"missing", 0, ErrProfileNotFound},
		{"", 0, ErrProfileNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			opt, err := ParseProfile(tt.input)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr != nil {
				assert.Nil(t, opt)
				return
			}

			g, err := New(opt)
			require.NoError(t, err)
			assert.Equal(t, tt.wantParam, g.param)
		})
	}
}
