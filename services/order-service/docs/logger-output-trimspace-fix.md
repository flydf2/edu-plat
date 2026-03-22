# 日志初始化失败修复（TrimSpace）

## 背景
启动 `order-service` 时可能出现类似报错：

`Failed to initialize logger: open : no such file or directory`

## 根因
日志输出路径 `log.output` 从 `configs/config.yaml` 或环境变量读取后，可能包含尾随空格/换行等不可见字符。
当输出值不满足 `stdout/空值` 的严格等值判断时，会把“空路径/空白字符串”传给 `os.OpenFile(...)`，导致 `open : ...`。

## 修复内容
在 `pkg/logger/logger.go` 的 `NewLogger` 中对 `level` 和 `output` 都做了 `strings.TrimSpace`，以保证判断逻辑稳定。

