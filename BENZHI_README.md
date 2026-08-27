# gold-acf: Go headless HTTP API and CLI for Gold-code periodic autocorrelation

用户给出两个 m 序列优选对的本原多项式、可选循环移位与 LFSR 种子，工具生成 Gold 码并算出周期 N=2^n−1、ACF 旁瓣集合与互相关三值集合。必须同时成立：零移位 ACF 等于码长 N、非零位移旁瓣与互相关均落在 Gold 三值内；n 过小、非本原、n 为 4 的倍数或非优选对必须报错。只反极性时 ACF 不变；循环移位后 ACF 形状不变；同族换码互相关仍须在三值内。

## How to run

```
go run . serve -addr :8080
go run . corr example/n7.json
```

## API

- `POST /api/corr` — preferred-pair JSON returns three-valued verdict.
- `POST /api/check` — polarity / cyclic-shift / family cross-checks.
- `GET /api/health` — liveness.

## Build

```
go build ./...
go test ./...
```

Module targets Go 1.21.
