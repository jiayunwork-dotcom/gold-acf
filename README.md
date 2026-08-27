# gold-acf

gold-acf 是一个 Gold 码周期自相关核算工具。它以 headless HTTP 服务加少量 CLI 交付，没有网页前端。用户以 JSON 给出两个 m 序列本原多项式（可附循环移位与 LFSR 初态），工具校验级数、多项式本原性与优选对关系，生成 Gold 码并核算周期自相关（ACF）旁瓣与周期互相关：要求零位移 ACF 恒等于码长 N=2^n−1，非零位移旁瓣与互相关都只落在钉死的 Gold 三值集合内。它是扩频序列内核核算，不做星座判决，也不做密码管理。

## HTTP API

```text
go run . serve -addr :8080
```

`POST /api/corr` 接受与 CLI 相同的算例 JSON，返回 n、N、三值集合、Gold 码 ACF 旁瓣、互相关集合以及是否合格。

`POST /api/check` 运行极性全反 / 循环移位 / 三值交叉规则。

`GET /api/health` 返回 `{"status":"ok"}`。

非法输入返回 HTTP 422。

## 用法

```text
go run . corr example/n7.json
```

`corr` 打印级数 n、码长 N、Gold 三值集合、两个 m 序列与首个 Gold 码（a⊕b）的 ACF 旁瓣集合、a×b 互相关集合，并给出是否三值合格。其它子命令：

```text
gold-acf corr <算例.json>     完整核算（N、ACF 旁瓣集合、互相关集合、是否三值）
gold-acf acf <算例.json>      打印各序列的自相关画像
gold-acf cross <算例.json>    打印两 m 序列的周期互相关集合
gold-acf family <算例.json>   生成 Gold 族并输出族统计
gold-acf check <算例.json>    交叉规则自查（极性全反 / 循环移位 / 三值）
gold-acf serve [-addr :8080]  启动 HTTP API
gold-acf version / help
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/n7.json | gold-acf corr -
```

### 算例格式

`example/n7.json` 是预置的 n=7 优选对算例（多项式对 x^7+x^3+1 与 x^7+x^3+x^2+x+1，N=127，三值 {-17, -1, 15}）：

```json
{
  "name": "Gold n=7 preferred pair",
  "n": 7,
  "poly_a": [7, 3, 0],
  "poly_b": [7, 3, 2, 1, 0],
  "shift_a": 0,
  "shift_b": 0,
  "seed_a": 1,
  "seed_b": 1
}
```

- `n` 是 LFSR 级数，周期 N=2^n−1，要求 n ≥ 3。
- `poly_a` / `poly_b` 是 m 序列本原多项式，可写幂指数数组 `[7,3,0]` 或多项式字符串 `"x^7+x^3+1"`。
- `shift_a` / `shift_b` 是基准循环移位（可选，默认 0）；`seed_a` / `seed_b` 是 LFSR 初态（可选，默认 1，不能为全零）。
- `name` / `notes` 可选，仅用于输出展示。

## 关键约定

- 周期相关 C(k)=Σ s_i·s_(i+k)，下标按码长 N 循环取模；不使用线性（非周期）相关冒充周期相关。
- Gold 三值集合由级数决定：n 奇数取 t=2^((n+1)/2)+1，n 偶数（非 4 的倍数）取 t=2^((n+2)/2)+1，三值为 {-1, -t, t-2}。n 是 4 的倍数时不存在优选对。
- 两个 m 序列必须是优选对，周期互相关全程落在三值集合内；否则判为不合格。
- 只把码片极性全反，ACF 不变；循环移位码字，ACF 形状不变；换同族成员，互相关仍在三值内（`check` 子命令可自查）。

## 失败行为

级数过小（n<3）、多项式为空、多项式不可本原、级数不一致、n 为 4 的倍数、两 m 序列不是优选对、JSON 非法、文件不存在——一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . corr example/n7.json
```

## 目录

- `internal/mseq/` — 本原多项式解析、LFSR 生成、本原性判定与序列基础运算
- `internal/corr/` — 周期相关、Gold 三值集合与合格性校验
- `internal/gold/` — 优选对校验、Gold 族生成、交叉规则自查与核算报表
- `example/` — 离线小算例
