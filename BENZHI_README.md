# gold-acf：Gold 码周期自相关核算命令行工具

gold-acf 读入两个 m 序列本原多项式（JSON，可附循环移位与 LFSR 初态），校验级数、本原性与优选对关系，生成 Gold 码并核算周期自相关旁瓣与周期互相关的 Gold 三值合格性。

## 构建 / 运行 / 测试

```text
go build ./...
go run . corr example/n7.json
go test ./...
```

其他子命令见项目 `README.md`：`acf`、`cross`、`family`、`check`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
