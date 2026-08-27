package gold

import (
	"gold-acf/internal/mseq"
)

func BuiltinExampleN7() *Config {
	pa, err := mseq.ParsePolynomial([]int{7, 3, 0})
	if err != nil {
		panic(err)
	}
	pb, err := mseq.ParsePolynomial([]int{7, 3, 2, 1, 0})
	if err != nil {
		panic(err)
	}
	return &Config{
		Name:   "builtin n=7 preferred pair",
		N:      7,
		PolyA:  pa,
		PolyB:  pb,
		ShiftA: 0,
		ShiftB: 0,
		SeedA:  1,
		SeedB:  1,
	}
}

func BuiltinExampleN5() *Config {
	pa, err := mseq.ParsePolynomial([]int{5, 2, 0})
	if err != nil {
		panic(err)
	}
	pb, err := mseq.ParsePolynomial([]int{5, 4, 3, 2, 0})
	if err != nil {
		panic(err)
	}
	return &Config{
		Name:  "builtin n=5 preferred pair",
		N:     5,
		PolyA: pa,
		PolyB: pb,
		SeedA: 1,
		SeedB: 1,
	}
}

func ExampleConfigs() map[int]*Config {
	return map[int]*Config{
		5: BuiltinExampleN5(),
		7: BuiltinExampleN7(),
	}
}
