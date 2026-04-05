# go-concurrency-limits

一个 Go 版本的自适应并发限流库，灵感与算法来源于 [Netflix/concurrency-limits](https://github.com/Netflix/concurrency-limits)。

## 1. 这个库解决什么问题

在高并发系统里，固定阈值限流（例如“最多 2000 并发”）在以下场景往往表现不佳：

- 流量突增时，固定阈值可能过高，导致排队延迟飙升甚至雪崩。
- 下游恢复后，固定阈值又可能过低，吞吐利用不充分。
- 不同流量类型（普通、调试、采样）需要差异化配额。

本项目提供 **基于延迟/丢弃反馈的动态并发限制**，让系统在变化的负载条件下自动寻找更合适的并发上限。

---

## 2. 核心能力概览

- 支持多种 limit 算法：
  - `AIMDLimit`：加性增大、乘性减小，简单稳健。
  - `VegasLimit`：通过无负载 RTT 与当前 RTT 差异感知排队压力。
  - `Gradient2Limit`：通过短期/长期 RTT 梯度估算可承载并发。
- 支持滑动窗口采样（`WindowedLimit`）：
  - 聚合一段时间内样本，减少单次请求抖动造成的误判。
- 支持两类 limiter：
  - `SimpleLimiter`：全局并发控制。
  - `PartitionedLimiter`：分区并发控制（为不同流量类别分配份额）。

---

## 3. 代码结构

```text
limits_core/
  limit/                  # 动态 limit 算法实现（AIMD / Vegas / Gradient2 / Windowed）
  limiter/                # 限流器实现（Simple / Partitioned）
  utils/                  # 通用工具
test/
  limit_test.go           # 压测型示例测试（耗时较长）
```

---

## 4. 快速开始

### 4.1 安装

```bash
go get github.com/Huafanfan/concurrency_limit
```

### 4.2 使用 `SimpleLimiter`（推荐入门）

```go
package main

import (
	"context"
	"time"

	"github.com/Huafanfan/concurrency_limit/limits_core/limit"
	"github.com/Huafanfan/concurrency_limit/limits_core/limit/window"
	"github.com/Huafanfan/concurrency_limit/limits_core/limiter"
)

func main() {
	algo := limit.NewAIMDLimit(
		100,                       // initialLimit
		limit.DefaultBackoffRatio, // backoffRatio
		50*time.Millisecond.Nanoseconds(),
		2000, // maxLimit
		10,   // minLimit
	)

	windowed := limit.NewWindowedLimit(
		algo,
		50*time.Millisecond.Nanoseconds(),  // minWindow
		200*time.Millisecond.Nanoseconds(), // maxWindow
		20,                                 // min samples
		5*time.Millisecond.Nanoseconds(),   // min RTT threshold
		window.NewPercentileSampleWindowFactory(0.9, 50),
	)

	l := limiter.NewSimpleLimiter(windowed)

	if listener := l.Acquire(context.Background()); listener != nil {
		// 业务逻辑
		time.Sleep(10 * time.Millisecond)
		listener.OnSuccess(time.Now().UnixNano())
	}
}
```

---

## 5. 分区限流（`PartitionedLimiter`）

`PartitionedLimiter` 允许你按业务类别切分配额，例如：

- `normal`: 98%
- `debug`: 1%
- `sample`: 1%

推荐使用类型安全的上下文注入方式（避免字符串 key 冲突）：

```go
ctx := limiter.WithPartitionName(context.Background(), "normal")
listener := partitionedLimiter.Acquire(ctx)
```

兼容历史代码：仍可读取 `context.WithValue(ctx, "name", "...")`。

---

## 6. 算法选择建议

- **AIMD**：逻辑简单，适合先跑通、快速上线。
- **Vegas**：对排队延迟变化更敏感，适合希望更细腻控制队列长度的场景。
- **Gradient2**：在延迟噪声可控时，通常能给出较平滑的自适应效果。

实践建议：

1. 先用 `AIMD + WindowedLimit` 落地；
2. 观察 P95/P99 延迟和拒绝率；
3. 再评估是否切换到 `Vegas` 或 `Gradient2`。

---

## 7. 测试与验证

运行核心单元测试：

```bash
go test ./limits_core/...
```

运行仓库全部测试（包含压测型长耗时测试）：

```bash
go test ./...
```

> `test/limit_test.go` 中包含大量 goroutine + sleep 的压力测试，执行时间较长，适合作为离线回归或 benchmark 场景。

---

## 8. 最近改进（本次重构）

- `PartitionedLimiter` 新增 `WithPartitionName`，支持类型安全 context key。
- 修复分区拒绝时退避等待使用错误时间单位的问题，`BackoffMillis` 现在按毫秒生效。
- `OnNewLimit` 现在同步更新 `UnknownPartition` 的 limit，避免未知流量分区限额失真。
- 增加了 `PartitionedLimiter` 相关单元测试，覆盖分区解析、未知分区更新、超限拒绝行为。

---

## 9. 注意事项

- 当前实现会输出算法日志（`log.Printf`），如果你在高 QPS 场景使用，请评估日志开销并自行改造日志级别/采样策略。
- 使用 `PartitionedLimiter` 时，请确保各分区 `Percent` 总和符合业务预期（通常建议接近 1.0）。
- 如果你需要阻塞等待而非快速拒绝，可按业务封装重试与超时策略。

---

## 10. 致谢

- Netflix concurrency-limits 的设计思想和实践经验。
- 本仓库贡献者与使用者反馈。

