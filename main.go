// Command gold-acf 是 Gold 码周期自相关核算命令行工具。
//
// 用户以 JSON 给出两个 m 序列本原多项式（可附循环移位与 LFSR 初态），
// 工具校验级数、本原性与优选对关系，生成 Gold 码并核算周期自相关
// 旁瓣与互相关的 Gold 三值合格性。
//
// 子命令：
//
//	gold-acf corr <算例.json>    打印 N、ACF 旁瓣集合、互相关集合、是否三值
//	gold-acf acf <算例.json>     打印两个 m 序列与首 Gold 码的自相关画像
//	gold-acf cross <算例.json>   打印两 m 序列的周期互相关集合
//	gold-acf family <算例.json>  生成 Gold 族并输出族统计
//	gold-acf check <算例.json>   交叉规则自查（极性全反 / 循环移位 / 三值）
//	gold-acf version             打印版本
//	gold-acf help                显示本帮助
//
// 算例文件路径可写 "-" 表示从 stdin 读取。
//
// 所有错误写入 stderr 并以非零退出码结束；非法输入绝不静默给出数值。
package main

import (
	"fmt"
	"os"

	"gold-acf/internal/corr"
	"gold-acf/internal/gold"
)

// version 是 CLI 版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `gold-acf —— Gold 码周期自相关核算

用法:
  gold-acf corr <算例.json>    打印 N、ACF 旁瓣集合、互相关集合、是否三值
  gold-acf acf <算例.json>     打印各序列的自相关画像（C(0)、旁瓣集合）
  gold-acf cross <算例.json>   打印两 m 序列的周期互相关集合
  gold-acf family <算例.json>  生成 Gold 族并输出族统计
  gold-acf check <算例.json>   交叉规则自查
  gold-acf version             打印版本
  gold-acf help                显示本帮助

算例示例:
  gold-acf corr example/n7.json

算例文件可写 "-" 从 stdin 读取：
  cat example/n7.json | gold-acf corr -

输入 JSON 字段:
  顶层: name（可选）、n（级数）、poly_a / poly_b（幂指数数组或
        多项式字符串）、shift_a / shift_b（可选循环移位，默认 0）、
        seed_a / seed_b（可选 LFSR 初态，默认 1）、notes（可选）

失败行为:
  级数过小（n<3）、多项式为空、多项式不可本原、n 为 4 的倍数、
  两 m 序列不是优选对、JSON 非法、文件不存在——一律向 stderr
  输出错误信息并以非零退出码结束。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 gold-acf help 查看用法")
	}
	switch args[0] {
	case "corr":
		if len(args) < 2 {
			fail("corr 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCorr(args[1])
	case "acf":
		if len(args) < 2 {
			fail("acf 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runACF(args[1])
	case "cross":
		if len(args) < 2 {
			fail("cross 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCross(args[1])
	case "family":
		if len(args) < 2 {
			fail("family 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runFamily(args[1])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("gold-acf %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 gold-acf help 查看用法", args[0])
	}
}

// runCorr 打印完整核算：N、ACF 旁瓣集合、互相关集合、是否三值。
func runCorr(path string) {
	p := loadPair(path)
	rep, err := gold.BuildReport(p)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(rep.String())
}

// runACF 打印各序列的自相关画像。
func runACF(path string) {
	p := loadPair(path)
	profA, err := corr.BuildProfile("m序列 a", p.A)
	if err != nil {
		fail("%v", err)
	}
	profB, err := corr.BuildProfile("m序列 b", p.B)
	if err != nil {
		fail("%v", err)
	}
	g, err := p.A.XOR(p.B)
	if err != nil {
		fail("%v", err)
	}
	profG, err := corr.BuildProfile("Gold 码 a⊕b", g)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== 自相关画像 (n=%d, N=%d) ==\n", p.N, p.Period())
	fmt.Println(profA.String())
	fmt.Println(profB.String())
	fmt.Println(profG.String())
	fmt.Printf("三值集合: %s\n", corr.ThriceString(p.N))
	fmt.Printf("a: %s\n", corr.VerdictOfACF(profA, p.N))
	fmt.Printf("b: %s\n", corr.VerdictOfACF(profB, p.N))
	fmt.Printf("a⊕b: %s\n", corr.VerdictOfACF(profG, p.N))
}

// runCross 打印两 m 序列的周期互相关集合。
func runCross(path string) {
	p := loadPair(path)
	cross, err := corr.BuildCrossProfile("a", "b", p.A, p.B)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== 周期互相关 (n=%d, N=%d) ==\n", p.N, p.Period())
	fmt.Printf("互相关集合: %s\n", corr.FormatValueSet(cross.Values))
	fmt.Printf("零位移: %d, 峰值(绝对值): %d\n", cross.ZeroLag(), cross.MaxAbs())
	fmt.Println(corr.CrossPeakTable("a", "b", cross, p.N))
}

// runFamily 生成 Gold 族并输出族统计。
func runFamily(path string) {
	p := loadPair(path)
	f, err := gold.MakeFamily(p)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== Gold 族 (n=%d) ==\n", p.N)
	fmt.Printf("族大小: %d (2^n+1)\n", f.Size)
	q, err := gold.FamilyQuality(f)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("族统计: %s\n", q.String())
	fmt.Printf("成员 0 (a) 前 24 位: %s\n", mustPrefix(f, 0))
	fmt.Printf("成员 2 (a⊕b) 前 24 位: %s\n", mustPrefix(f, 2))
}

// runCheck 执行交叉规则自查。
func runCheck(path string) {
	p := loadPair(path)
	results, err := gold.RunAllChecks(p)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== 交叉规则自查: %s ==\n", displayName(p.Config))
	for _, r := range results {
		mark := "PASS"
		if !r.Pass {
			mark = "FAIL"
		}
		fmt.Printf("  [%s] %s: %s\n", mark, r.Name, r.Detail)
	}
}

// loadPair 加载算例并构建优选对；任何校验失败都直接报错退出。
func loadPair(path string) *gold.Pair {
	c, err := gold.LoadConfig(path)
	if err != nil {
		fail("%v", err)
	}
	p, err := gold.BuildPair(c)
	if err != nil {
		fail("%v", err)
	}
	return p
}

// displayName 返回算例名称或占位。
func displayName(c *gold.Config) string {
	if c == nil || c.Name == "" {
		return "(未命名算例)"
	}
	return c.Name
}

// mustPrefix 取族成员前 24 位文本（失败时直接退出）。
func mustPrefix(f *gold.Family, i int) string {
	s, err := f.Member(i)
	if err != nil {
		fail("%v", err)
	}
	pre, err := s.Prefix(24)
	if err != nil {
		fail("%v", err)
	}
	return pre.String()
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "gold-acf: "+format+"\n", a...)
	os.Exit(1)
}
