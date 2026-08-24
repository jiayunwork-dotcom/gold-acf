package mseq

import (
	"strings"
	"testing"
)

// acfValues computes the periodic autocorrelation profile of a sequence.
func acfValues(s *Sequence) []int {
	out := make([]int, s.N)
	for k := 0; k < s.N; k++ {
		out[k] = s.Dot(s.Shift(k))
	}
	return out
}

// uniqueSet returns distinct integers in ascending order.
func uniqueSet(vals []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, v := range vals {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func TestMakeMSequenceN7(t *testing.T) {
	p, err := ParsePolynomial([]int{7, 3, 0})
	if err != nil {
		t.Fatalf("ParsePolynomial = %v", err)
	}
	m, err := MakeMSequence(p, 1)
	if err != nil {
		t.Fatalf("MakeMSequence = %v", err)
	}
	if got, want := m.Period, 127; got != want {
		t.Errorf("Period = %d, want %d", got, want)
	}
	if got, want := m.Sequence.Balance(), -1; got != want {
		t.Errorf("Balance = %d, want %d", got, want)
	}
	acf := acfValues(m.Sequence)
	if got, want := acf[0], 127; got != want {
		t.Errorf("C(0) = %d, want %d", got, want)
	}
	side := uniqueSet(acf[1:])
	if got, want := len(side), 1; got != want {
		t.Errorf("sidelobe distinct count = %d, want %d (set %v)", got, want, side)
	}
	if got, want := side[0], -1; got != want {
		t.Errorf("sidelobe = %d, want %d", got, want)
	}
}

func TestMakeMSequenceRejects(t *testing.T) {
	cases := []struct {
		name  string
		poly  []int
		seed  uint64
		want  string
	}{
		{"degree too small", []int{2, 1, 0}, 1, "级数太小"},
		{"zero seed", []int{7, 3, 0}, 0, "初态不能为全零"},
		{"non primitive", []int{7, 0}, 1, "多项式不可本原"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParsePolynomial(tc.poly)
			if err != nil {
				t.Fatalf("ParsePolynomial = %v", err)
			}
			_, err = MakeMSequence(p, tc.seed)
			if err == nil {
				t.Errorf("MakeMSequence = nil error, want %q", tc.want)
				return
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestParsePolynomialValidation(t *testing.T) {
	cases := []struct {
		name string
		poly []int
		want string
	}{
		{"empty", nil, "多项式为空"},
		{"empty slice", []int{}, "多项式为空"},
		{"missing constant", []int{7, 3}, "缺少常数项"},
		{"duplicate exponent", []int{7, 3, 3, 0}, "幂指数重复"},
		{"not descending", []int{7, 1, 3, 0}, "未严格降序"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParsePolynomial(tc.poly)
			if err == nil {
				t.Errorf("ParsePolynomial = nil error, want %q", tc.want)
				return
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tc.want)
			}
		})
	}
	if _, err := ParsePolynomialString("x^7+x^3+1"); err != nil {
		t.Errorf("ParsePolynomialString valid = %v, want nil", err)
	}
}

func TestPolynomialTapMask(t *testing.T) {
	p, err := ParsePolynomial([]int{7, 3, 0})
	if err != nil {
		t.Fatalf("ParsePolynomial = %v", err)
	}
	if got, want := p.TapMask(), uint64(0b1000100); got != want {
		t.Errorf("TapMask = %#b, want %#b", got, want)
	}
	if got, want := p.TapCount(), 2; got != want {
		t.Errorf("TapCount = %d, want %d", got, want)
	}
}

func TestSequenceShiftProperties(t *testing.T) {
	p, _ := ParsePolynomial([]int{7, 3, 0})
	m, err := MakeMSequence(p, 1)
	if err != nil {
		t.Fatalf("MakeMSequence = %v", err)
	}
	s := m.Sequence
	for _, k := range []int{0, 1, 7, 63, 126} {
		sh := s.Shift(k)
		for i := 0; i < 8; i++ {
			if got, want := sh.At(i), s.At(i+k); got != want {
				t.Errorf("Shift(%d).At(%d) = %d, want %d", k, i, got, want)
			}
		}
	}
	if got, want := s.Shift(127).Equal(s), true; got != want {
		t.Errorf("Shift(N).Equal = %v, want %v", got, want)
	}
}

func TestInvertAndXOR(t *testing.T) {
	p, _ := ParsePolynomial([]int{7, 3, 0})
	a, _ := MakeMSequence(p, 1)
	s := a.Sequence
	neg := s.Invert()
	if got, want := neg.Balance(), 1; got != want {
		t.Errorf("Invert().Balance = %d, want %d", got, want)
	}
	x, err := s.XOR(neg)
	if err != nil {
		t.Fatalf("XOR = %v", err)
	}
	if got, want := x.Balance(), -127; got != want {
		t.Errorf("XOR(a,~a).Balance = %d, want %d", got, want)
	}
	if got, want := s.Dot(s), 127; got != want {
		t.Errorf("Dot(s,s) = %d, want %d", got, want)
	}
}
