# 日志初始化失败修复（TrimSpace）

## 背景
启动 `trace-service` 时可能出现类似报错：

`Failed to initialize logger: open : no such file or directory`

## 根因
日志输出路径 `logging.output` 从 `configs/config.yaml` 或环境变量读取后，可能包含尾随空格/换行等不可见字符。
由于原逻辑只判断 `output == "stdout"` 或 `output == ""`，当 `output` 为“空白字符串”时会继续走到 `os.OpenFile(...)`，从而触发 `open : ...`。

## 修复内容
在 `pkg/logger/logger.go` 的 `InitLogger` 中对 `config.Output` 做了 `strings.TrimSpace`，再进行 `stdout/空值` 判断与文件打开。

