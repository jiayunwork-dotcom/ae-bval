# ae-bval：声发射 Gutenberg–Richter b 值核算命令行工具

ae-bval 输入一组声发射事件幅度（dB），输出 b 值、a 值、事件数与可信度标记。

## 构建 / 运行 / 测试

```text
go build ./...
go run . fit example/tensile-ae.json
go test ./...
```

`go run . fit example/tensile-ae.json` 打印 b、a、N 与是否可信；
也可加 `--table` 查看累积频度对照表。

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
