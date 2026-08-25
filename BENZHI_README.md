Go 实现的声发射 Gutenberg-Richter b 值分析服务，默认启动 HTTP 在 :8080 提供 b 值拟合与双数据集对比接口，也可通过 fit/compare 子命令在命令行对 JSON 事件集做离线分析。

## 构建与启动

```bash
go build -o ae-bval .
./ae-bval                            # 启动 HTTP 服务 :8080
./ae-bval fit example/tensile-ae.json  # 命令行拟合
```

## 评测镜像

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh ae-bval
```
