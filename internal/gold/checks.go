package gold

import (
	"fmt"

	"gold-acf/internal/corr"
)

// CheckResult 是一条交叉规则自查结论。
type CheckResult struct {
	Name   string
	Pass   bool
	Detail string
}

// RunAllChecks 执行全部交叉规则自查：
//
//	1. 极性全反 ACF 不变        —— s 与 -s 的自相关逐位移相同
//	2. 循环移位 ACF 形状不变    —— s 与 s.Shift(k) 的旁瓣集合相同
//	3. C(0) == N                —— 零位移自相关恒等码长
//	4. 族内互相关仍三值         —— 换一条同族 Gold，互相关不出三值
//	5. 周期相关非线性           —— 线性相关旁瓣集合对不上周期三值（对照）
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

// checkInvertACF 校验极性全反不改变自相关。
func checkInvertACF() (bool, string, error) {
	// 使用内置 n=7 优选对作为自查基准。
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
	live := corr.TakeAcfLive(acfS)
	for k := range acfInv {
		if k >= len(live) || live[k] != acfInv[k] {
			got := 0
			if k < len(live) {
				got = live[k]
			}
			return false, fmt.Sprintf("位移 %d: %d vs %d", k, got, acfInv[k]), nil
		}
	}
	return true, fmt.Sprintf("ACF 全位移一致 (N=%d)", s.N), nil
}

// checkShiftACF 校验循环移位不改变自相关旁瓣集合。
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

// checkZeroLag 校验 C(0) == N。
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

// checkFamilyCross 校验换同族成员互相关仍三值。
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

// checkPeriodicNotLinear 对照线性相关与周期相关：线性相关旁瓣集合
// 不能正确落在 Gold 三值内，从而证明核算走的是周期相关。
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
	// 周期相关集合必为三值。
	perSet := corr.ValueSet(p.Cross)
	if sameSet(linSet, perSet) {
		return false, "线性与周期相关集合完全一致，无法区分（核算实现可疑）", nil
	}
	if withinThrice {
		// 线性相关碰巧也在三值内的情况：用旁瓣集合差异兜底。
		acfLin, _ := corr.FullLinearCorrelation(p.A, p.A)
		acfPer, _ := corr.AutoCorrelation(p.A)
		if sameSet(corr.ValueSet(acfLin), corr.ValueSet(corr.Sidelobes(acfPer))) {
			return false, "线性相关旁瓣集合与周期旁瓣集合一致，疑似未用周期相关", nil
		}
	}
	return true, fmt.Sprintf("周期相关集合 %v 与线性相关集合 %v 可区分",
		corr.FormatValueSet(perSet), corr.FormatValueSet(linSet)), nil
}

// sameSet 报告两个整数集合是否相等（忽略顺序与重复）。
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

// makeBuiltinPair 构造内置 n=7 优选对，供自查基准使用。
func makeBuiltinPair() (*Pair, error) {
	c := BuiltinExampleN7()
	return BuildPair(c)
}
