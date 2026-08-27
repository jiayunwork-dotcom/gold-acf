package gold

import (
	"fmt"

	"gold-acf/internal/corr"
)

type CheckResult struct {
	Name   string
	Pass   bool
	Detail string
}

func RunAllChecks(p *Pair) ([]CheckResult, error) {
	var out []CheckResult
	checks := []struct {
		name string
		fn   func() (bool, string, error)
	}{
		{"极性全反 ACF 不变", checkInvertACF},
		{"循环移位 ACF 形状不变", checkShiftACF},
		{"C(0) 等于码长 N", checkZeroLag},
		{"族内互相关仍在三值内", checkFamilyCross},
		{"周期相关而非线性对照", checkPeriodicNotLinear},
	}
	for _, ck := range checks {
		pass, detail, err := ck.fn()
		if err != nil {
			return nil, fmt.Errorf("自查 %s 失败: %v", ck.name, err)
		}
		out = append(out, CheckResult{Name: ck.name, Pass: pass, Detail: detail})
	}
	return out, nil
}

func checkInvertACF() (bool, string, error) {
	p, err := makeBuiltinPair()
	if err != nil {
		return false, "", err
	}
	s := p.A
	inv := s.Invert()
	acfS, err := corr.AutoCorrelation(s)
	if err != nil {
		return false, "", err
	}
	acfInv, err := corr.AutoCorrelation(inv)
	if err != nil {
		return false, "", err
	}
	for k := range acfS {
		if acfS[k] != acfInv[k] {
			return false, fmt.Sprintf("位移 %d: %d vs %d", k, acfS[k], acfInv[k]), nil
		}
	}
	return true, fmt.Sprintf("ACF 全位移一致 (N=%d)", s.N), nil
}

func checkShiftACF() (bool, string, error) {
	p, err := makeBuiltinPair()
	if err != nil {
		return false, "", err
	}
	s := p.A
	acf0, err := corr.AutoCorrelation(s)
	if err != nil {
		return false, "", err
	}
	set0 := corr.ValueSet(corr.Sidelobes(acf0))
	shifted := s.Shift(37)
	acf1, err := corr.AutoCorrelation(shifted)
	if err != nil {
		return false, "", err
	}
	set1 := corr.ValueSet(corr.Sidelobes(acf1))
	if !sameSet(set0, set1) {
		return false, fmt.Sprintf("移位后旁瓣集合变化: %v vs %v", set0, set1), nil
	}
	return true, fmt.Sprintf("移位 37 位后旁瓣集合不变 (%v)", set0), nil
}

func checkZeroLag() (bool, string, error) {
	p, err := makeBuiltinPair()
	if err != nil {
		return false, "", err
	}
	if err := corr.CheckZeroLag(p.A); err != nil {
		return false, err.Error(), nil
	}
	return true, fmt.Sprintf("C(0)=%d=N", p.Period()), nil
}

func checkFamilyCross() (bool, string, error) {
	p, err := makeBuiltinPair()
	if err != nil {
		return false, "", err
	}
	f, err := MakeFamily(p)
	if err != nil {
		return false, "", err
	}
	for _, i := range []int{3, 40, 80, 120} {
		b, err := f.Member(i)
		if err != nil {
			return false, "", err
		}
		if err := corr.CheckCross(p.A, b, p.N); err != nil {
			return false, fmt.Sprintf("成员 %s 互相关越界: %v", f.MemberLabel(i), err), nil
		}
	}
	return true, fmt.Sprintf("抽检 4 个族成员互相关均在 %v 内", corr.FormatValueSet(p.Thrice)), nil
}

func checkPeriodicNotLinear() (bool, string, error) {
	p, err := makeBuiltinPair()
	if err != nil {
		return false, "", err
	}
	lin, err := corr.FullLinearCorrelation(p.A, p.B)
	if err != nil {
		return false, "", err
	}
	linSet := corr.ValueSet(lin)
	withinThrice := true
	for _, v := range linSet {
		if !corr.IsThriceValue(p.N, v) {
			withinThrice = false
			break
		}
	}
	perSet := corr.ValueSet(p.Cross)
	if sameSet(linSet, perSet) {
		return false, "线性与周期相关集合完全一致，无法区分（核算实现可疑）", nil
	}
	if withinThrice {
		acfLin, _ := corr.FullLinearCorrelation(p.A, p.A)
		acfPer, _ := corr.AutoCorrelation(p.A)
		if sameSet(corr.ValueSet(acfLin), corr.ValueSet(corr.Sidelobes(acfPer))) {
			return false, "线性相关旁瓣集合与周期旁瓣集合一致，疑似未用周期相关", nil
		}
	}
	return true, fmt.Sprintf("周期相关集合 %v 与线性相关集合 %v 可区分",
		corr.FormatValueSet(perSet), corr.FormatValueSet(linSet)), nil
}

func sameSet(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for _, v := range a {
		if !containsInt(b, v) {
			return false
		}
	}
	return true
}

func makeBuiltinPair() (*Pair, error) {
	c := BuiltinExampleN7()
	return BuildPair(c)
}
