package corr

import (
	"strings"
	"testing"

	"gold-acf/internal/mseq"
)

func n7Sequences(t *testing.T) (*mseq.Sequence, *mseq.Sequence) {
	t.Helper()
	pa, err := mseq.ParsePolynomial([]int{7, 3, 0})
	if err != nil {
		t.Fatalf("ParsePolynomial a = %v", err)
	}
	pb, err := mseq.ParsePolynomial([]int{7, 3, 2, 1, 0})
	if err != nil {
		t.Fatalf("ParsePolynomial b = %v", err)
	}
	ma, err := mseq.MakeMSequence(pa, 1)
	if err != nil {
		t.Fatalf("MakeMSequence a = %v", err)
	}
	mb, err := mseq.MakeMSequence(pb, 1)
	if err != nil {
		t.Fatalf("MakeMSequence b = %v", err)
	}
	return ma.Sequence, mb.Sequence
}

func TestPeriodicCorrelationZeroLag(t *testing.T) {
	a, b := n7Sequences(t)
	for _, s := range []*mseq.Sequence{a, b} {
		acf, err := AutoCorrelation(s)
		if err != nil {
			t.Fatalf("AutoCorrelation = %v", err)
		}
		if got, want := acf[0], s.N; got != want {
			t.Errorf("C(0) = %d, want %d", got, want)
		}
	}
	c0, err := PeriodicCorrelation(a, b, 0)
	if err != nil {
		t.Fatalf("PeriodicCorrelation = %v", err)
	}
	zeroLag := a.Dot(b)
	if got, want := c0, zeroLag; got != want {
		t.Errorf("cross C(0) = %d, want Dot = %d", got, want)
	}
}

func TestPeriodicCorrelationLengthMismatch(t *testing.T) {
	a, b := n7Sequences(t)
	short, err := a.Prefix(10)
	if err != nil {
		t.Fatalf("Prefix = %v", err)
	}
	_, err = PeriodicCorrelation(short, b, 0)
	if err == nil {
		t.Errorf("PeriodicCorrelation = nil error, want length mismatch")
		return
	}
	if !strings.Contains(err.Error(), "长度不一致") {
		t.Errorf("error = %q, want it to contain %q", err.Error(), "长度不一致")
	}
}

func TestThriceValuesN7(t *testing.T) {
	vals, ok := GoldThriceValues(7)
	if !ok {
		t.Fatalf("GoldThriceValues(7) ok = false, want true")
	}
	if got, want := formatForTest(vals), "{-17, -1, 15}"; got != want {
		t.Errorf("GoldThriceValues(7) = %s, want %s", got, want)
	}
	for _, v := range vals {
		if !IsThriceValue(7, v) {
			t.Errorf("IsThriceValue(7, %d) = false, want true", v)
		}
	}
	if IsThriceValue(7, 16) {
		t.Errorf("IsThriceValue(7, 16) = true, want false")
	}
}

func TestThriceValuesNoPair(t *testing.T) {
	for _, n := range []int{4, 8, 12} {
		if _, ok := GoldThriceValues(n); ok {
			t.Errorf("GoldThriceValues(%d) ok = true, want false", n)
		}
		if HasPreferredPair(n) {
			t.Errorf("HasPreferredPair(%d) = true, want false", n)
		}
	}
}

func TestThriceValuesN5(t *testing.T) {
	vals, ok := GoldThriceValues(5)
	if !ok {
		t.Fatalf("GoldThriceValues(5) ok = false, want true")
	}
	if got, want := formatForTest(vals), "{-9, -1, 7}"; got != want {
		t.Errorf("GoldThriceValues(5) = %s, want %s", got, want)
	}
}

func TestCheckACFGoldCode(t *testing.T) {
	a, b := n7Sequences(t)
	g, err := a.XOR(b)
	if err != nil {
		t.Fatalf("XOR = %v", err)
	}
	if err := CheckACF(a, 7); err != nil {
		t.Errorf("CheckACF(a) = %v, want nil", err)
	}
	if err := CheckACF(g, 7); err != nil {
		t.Errorf("CheckACF(gold) = %v, want nil", err)
	}
	if err := CheckCross(a, b, 7); err != nil {
		t.Errorf("CheckCross = %v, want nil", err)
	}
}

func TestLinearVsPeriodicDistinct(t *testing.T) {
	a, b := n7Sequences(t)
	per, err := FullPeriodicCorrelation(a, b)
	if err != nil {
		t.Fatalf("FullPeriodicCorrelation = %v", err)
	}
	lin, err := FullLinearCorrelation(a, b)
	if err != nil {
		t.Fatalf("FullLinearCorrelation = %v", err)
	}
	perSet := ValueSet(per)
	linSet := ValueSet(lin)
	if len(perSet) != 3 {
		t.Errorf("periodic cross set size = %d, want 3", len(perSet))
	}
	if len(linSet) <= 3 {
		t.Errorf("linear cross set size = %d, want > 3", len(linSet))
	}
	if sameIntSet(perSet, linSet) {
		t.Errorf("periodic and linear sets identical: %v", perSet)
	}
}

func TestLinearCorrelationInvalidShift(t *testing.T) {
	a, b := n7Sequences(t)
	_, err := LinearCorrelation(a, b, 127)
	if err == nil {
		t.Errorf("LinearCorrelation(k=N) = nil error, want shift out of range")
	}
}

func formatForTest(vals []int) string {
	return FormatValueSet(vals)
}

func sameIntSet(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for _, v := range a {
		found := false
		for _, w := range b {
			if v == w {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
