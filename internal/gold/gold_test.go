package gold

import (
	"strings"
	"testing"

	"gold-acf/internal/corr"
	"gold-acf/internal/mseq"
)

func TestBuildPairN7(t *testing.T) {
	c := BuiltinExampleN7()
	p, err := BuildPair(c)
	if err != nil {
		t.Fatalf("BuildPair = %v", err)
	}
	if got, want := p.Period(), 127; got != want {
		t.Errorf("Period = %d, want %d", got, want)
	}
	thrice, ok := corr.GoldThriceValues(7)
	if !ok {
		t.Fatalf("GoldThriceValues(7) = not ok")
	}
	for _, v := range p.Cross {
		if !corr.IsThriceValue(7, v) {
			t.Errorf("cross value %d not in thrice %v", v, thrice)
		}
	}
	if !p.IsPreferred() {
		t.Errorf("IsPreferred = false, want true")
	}
	rep, err := BuildReport(p)
	if err != nil {
		t.Fatalf("BuildReport = %v", err)
	}
	if !rep.ACFOK || !rep.CrossOK {
		t.Errorf("report verdict = ACFOK=%v CrossOK=%v, want both true", rep.ACFOK, rep.CrossOK)
	}
	if got, want := corr.FormatValueSet(rep.CrossSet), "{-17, -1, 15}"; got != want {
		t.Errorf("CrossSet = %s, want %s", got, want)
	}
}

func TestBuildPairRejects(t *testing.T) {
	cases := []struct {
		name string
		mut  func(c *Config)
		want string
	}{
		{"degree too small", func(c *Config) { c.N = 2; c.PolyA, _ = mseq.ParsePolynomial([]int{2, 1, 0}); c.PolyB, _ = mseq.ParsePolynomial([]int{2, 1, 0}) }, "级数太小"},
		{"empty poly a", func(c *Config) { c.PolyA = nil }, "多项式 poly_a 为空"},
		{"degree mismatch", func(c *Config) { c.N = 5 }, "级数不一致"},
		{"non preferred", func(c *Config) { c.PolyB, _ = mseq.ParsePolynomial([]int{7, 4, 0}) }, "不是优选对"},
		{"n multiple of 4", func(c *Config) { c.N = 8; c.PolyA, _ = mseq.ParsePolynomial([]int{8, 4, 3, 2, 0}); c.PolyB, _ = mseq.ParsePolynomial([]int{8, 5, 3, 2, 0}) }, "不存在 Gold 优选对"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := BuiltinExampleN7()
			tc.mut(c)
			_, err := BuildPair(c)
			if err == nil {
				t.Errorf("BuildPair = nil error, want %q", tc.want)
				return
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestGoldFamilySizeAndThrice(t *testing.T) {
	c := BuiltinExampleN7()
	p, err := BuildPair(c)
	if err != nil {
		t.Fatalf("BuildPair = %v", err)
	}
	f, err := MakeFamily(p)
	if err != nil {
		t.Fatalf("MakeFamily = %v", err)
	}
	if got, want := f.Size, 129; got != want {
		t.Errorf("family size = %d, want %d", got, want)
	}
	if got, want := FamilySize(7), 129; got != want {
		t.Errorf("FamilySize(7) = %d, want %d", got, want)
	}
	// All family members must keep three-valued cross-correlation with a.
	a := p.A
	for i := 1; i < len(f.Members); i++ {
		if err := corr.CheckCross(a, f.Members[i], 7); err != nil {
			t.Errorf("member %d cross-correlation: %v", i, err)
		}
	}
}

func TestFamilyQualityN7(t *testing.T) {
	c := BuiltinExampleN7()
	p, err := BuildPair(c)
	if err != nil {
		t.Fatalf("BuildPair = %v", err)
	}
	f, err := MakeFamily(p)
	if err != nil {
		t.Fatalf("MakeFamily = %v", err)
	}
	q, err := FamilyQuality(f)
	if err != nil {
		t.Fatalf("FamilyQuality = %v", err)
	}
	if got, want := q.ACFThriceOK, q.Total; got != want {
		t.Errorf("ACFThriceOK = %d, want %d", got, want)
	}
	if !q.IsFullQualified() {
		t.Errorf("IsFullQualified = false, want true (%s)", q.String())
	}
}

func TestRunAllChecksPass(t *testing.T) {
	c := BuiltinExampleN7()
	p, err := BuildPair(c)
	if err != nil {
		t.Fatalf("BuildPair = %v", err)
	}
	results, err := RunAllChecks(p)
	if err != nil {
		t.Fatalf("RunAllChecks = %v", err)
	}
	if got, want := len(results), 5; got != want {
		t.Errorf("check count = %d, want %d", got, want)
	}
	for _, r := range results {
		if !r.Pass {
			t.Errorf("check %q = FAIL: %s", r.Name, r.Detail)
		}
	}
}

func TestLoadConfigJSON(t *testing.T) {
	data := []byte(`{
		"name": "t",
		"n": 7,
		"poly_a": [7, 3, 0],
		"poly_b": "x^7+x^3+x^2+x+1",
		"seed_a": 1
	}`)
	c, err := DecodeConfig(data)
	if err != nil {
		t.Fatalf("DecodeConfig = %v", err)
	}
	if got, want := c.N, 7; got != want {
		t.Errorf("N = %d, want %d", got, want)
	}
	if got, want := c.SeedA, uint64(1); got != want {
		t.Errorf("SeedA default = %d, want %d", got, want)
	}
	if got, want := c.SeedB, uint64(1); got != want {
		t.Errorf("SeedB default = %d, want %d", got, want)
	}
	p, err := BuildPair(c)
	if err != nil {
		t.Fatalf("BuildPair = %v", err)
	}
	if got, want := p.Period(), 127; got != want {
		t.Errorf("Period = %d, want %d", got, want)
	}
}

func TestLoadConfigBadJSON(t *testing.T) {
	_, err := DecodeConfig([]byte(`{nope`))
	if err == nil {
		t.Errorf("DecodeConfig bad JSON = nil error, want error")
	}
}
