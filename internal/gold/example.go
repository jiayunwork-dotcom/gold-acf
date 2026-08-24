package gold

import (
	"gold-acf/internal/mseq"
)

// BuiltinExampleN7 返回内置 n=7 优选对算例。
//
// 多项式对 x^7+x^3+1 与 x^7+x^3+x^2+x+1 是经典 Gold 优选对，
// 周期互相关三值为 {-17, -1, 15}，与 example/n7.json 一致。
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

// BuiltinExampleN5 返回内置 n=5 优选对算例。
// 多项式对 x^5+x^2+1 与 x^5+x^4+x^3+x^2+1，三值为 {-9, -1, 7}。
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
		Name:   "builtin n=5 preferred pair",
		N:      5,
		PolyA:  pa,
		PolyB:  pb,
		SeedA:  1,
		SeedB:  1,
	}
}

// ExampleConfigs 返回内置算例表（按 n 检索）。
func ExampleConfigs() map[int]*Config {
	return map[int]*Config{
		5: BuiltinExampleN5(),
		7: BuiltinExampleN7(),
	}
}
