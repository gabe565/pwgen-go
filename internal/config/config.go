package config

import (
	"gabe565.com/pwgen/internal/profile"
	"gabe565.com/pwgen/internal/wordlist"
)

type Config struct {
	File string `toml:"-"`

	Count    int         `toml:"count"    comment:"Number of passphrases to generate."`
	Profile  profile.Ref `toml:"profile"  comment:"Default profile used to generate passphrases."`
	Param    any         `toml:"-"`
	Profiles profile.Map `toml:"profiles" comment:"Preconfigured profiles and default parameters."`
	Wordlist string      `toml:"wordlist" comment:"Wordlist source. (one of: long, short1, short2, or a file path)"`
	Template string      `toml:"template" comment:"Default template used to generate passphrases. If not empty, will override the default profile."`
}

func New() *Config {
	return &Config{
		Count:    10,
		Profile:  profile.DefaultRef(),
		Profiles: profile.Defaults(),
		Wordlist: wordlist.Long.String(),
	}
}
