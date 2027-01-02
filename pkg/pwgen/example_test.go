package pwgen_test

import (
	"fmt"

	"gabe565.com/pwgen/pkg/pwgen"
)

func Example() { //nolint:testableexamples // The output is random
	g, err := pwgen.New(pwgen.Diceware(5))
	if err != nil {
		panic(err)
	}

	passphrase, err := g.Generate()
	if err != nil {
		panic(err)
	}
	fmt.Println(passphrase)
}

func ExampleWithTemplate() {
	g, err := pwgen.New(
		pwgen.WithTemplate(`{{ words . | join "-" | upper }}`, 3),
		pwgen.WithWordlist([]string{"example"}),
	)
	if err != nil {
		panic(err)
	}

	passphrase, err := g.Generate()
	if err != nil {
		panic(err)
	}
	fmt.Println(passphrase)
	// Output: EXAMPLE-EXAMPLE-EXAMPLE
}

func ExampleParseProfile() {
	profile, err := pwgen.ParseProfile("words:3")
	if err != nil {
		panic(err)
	}

	g, err := pwgen.New(profile, pwgen.WithWordlist([]string{"example"}))
	if err != nil {
		panic(err)
	}

	passphrase, err := g.Generate()
	if err != nil {
		panic(err)
	}
	fmt.Println(passphrase)
	// Output: example example example
}
