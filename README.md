# ae-bval

ae-bval 是一个声发射（Acoustic Emission）Gutenberg–Richter b 值核算工具。
输入一组试验记录到的声发射事件幅度（dB），命令行输出 b 值、a 值、事件数
与拟合残差，并给出结论是否可信。

b 值描述大小事件的比例：b 接近 1 时事件按指数规律随幅度变稀，b 明显偏离
1 时损伤模式更集中。拉伸损伤声发射事件的 b 值通常落在 0.8–1.5 常见带内。

## 用法

```sh
ae-bval fit example/tensile-ae.json
```

输出示例：

```text
文件: example/tensile-ae.json
事件: 60 条，幅度 40.1..71.4 dB，跨度 31.3 dB
方法: mle
b = 1.242
a = 4.269
N = 60
残差 RMS = 0.060
b 标准误 = 0.160
可信: true（可信）
```

`fit` 子命令接受三种 JSON 形态：纯数值数组（每项是一个事件幅度 dB）、
事件对象数组（`amplitude_db` 字段）、或带 `label`/`events` 的包容器。
路径写 `-` 时从标准输入读取。

其他子命令：

- `ae-bval fit example/tensile-ae.json --table`：追加累积频度对照表。
- `ae-bval fit example/tensile-ae.json --method lsq`：改用最小二乘拟合。
- `ae-bval summary example/tensile-ae.json`：只打印事件集摘要。
- `ae-bval check example/tensile-ae.json`：核对平移与加倍交叉规则。

## 统计口径

事件峰值幅度以 dB 记录，拟合前统一换算为当量震级：

```text
M = AmplitudeDB / 20
```

Gutenberg–Richter 关系写作：

```text
log10 N(>=M) = a - b*M
```

其中 N(>=M) 是幅度不低于 M 的累积事件数。默认用最大似然估计
（Aki 1965），全部事件参与拟合，不丢弃大事件：

```text
b = log10(e) / (mean(M) - Mc)
a = log10(N) + b*Mc
```

其中 `Mc = min(M)` 是最小完整震级，`mean(M)` 是全部事件的平均当量震级。
`--method lsq` 改用最小二乘对累积频度表做线性回归，作为对照手段。

## 校验与可信度

以下情况直接报错（stderr + 非零退出码）：

- 事件表为空。
- 事件数少于 8。
- 幅度跨度小于 6 dB，或所有事件幅度完全相同。
- 拟合结果 b 值非正（数据形态异常）。

可信度判定（`Credible` 标记）要求同时满足：事件数不少于 20、幅度跨度
不少于 10 dB、累积频度域拟合残差 RMS 不大于 0.30。

## 交叉规则

拟合满足以下不变量，可用于核验结果的一致性：

- 整表幅度同时加一个常数（如 6 dB，对应灵敏度校准）：b 不变，a 变化。
- 只把小事件复制一倍：低幅度端更密，b 变大。
- 只把大事件复制一倍：高幅度端更密，b 变小。

`ae-bval check example/tensile-ae.json` 对输入事件集逐条执行这三项验证。

## 构建与测试

需要 Go 1.21+。

```sh
go build ./...
go test ./...
go run . fit example/tensile-ae.json
```

测试覆盖幅度换算、输入校验、累积频度、最大似然与最小二乘拟合、
平移/加倍交叉规则、可信度判定以及 CLI 端到端报告。

## 目录结构

```text
main.go              子命令接线入口
internal/ae          事件数据、幅度换算与统计校验
internal/grfit       Gutenberg–Richter 拟合
internal/cli         子命令、JSON 输入与报告输出
example/             离线小算例
```
