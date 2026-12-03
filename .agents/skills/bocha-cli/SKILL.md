---
name: bocha-cli
description: 使用博查 BochaCLI 搜索网页和多模态来源、获取带来源的 AI 回答、重排已有文本或用 Jev 对给定上下文做结构化决策。用户指定博查搜索、bocha 命令、博查密钥或账户余额时使用。
---

# BochaCLI

适用于已发布的 `v0.1.0`。下文用 `bocha` 表示可执行文件。在源码仓库中运行已构建的版本时可用 `./dist/bocha`，Windows 使用对应的 `bocha.exe`。

- **用户给出需求**，先按想得到的结果选择命令。相近任务的取舍和完成条件见 [best_practise](references/best_practise.md)。
- **已经知道命令**，从 [cli_usage 目录](references/cli_usage.md) 打开对应的一页，查输入、示例和返回字段。版本有疑问时可离线运行 `bocha --version` 和具体子命令的 `--help`。

例如，用户要官方网页和摘要，可直接运行：

```sh
bocha web search "Go 兼容性承诺" --include go.dev --summary --count 5 --output json
```

从 `data.webPages.value` 读取标题、URL 和可用摘要。面向用户引用实际返回的来源链接。脚本分别读取 stdout、stderr 和进程退出码；需要结构化结果时显式选输出格式，默认是文本。

遇到凭据问题时用 `bocha auth status --output json` 查看生效来源和脱敏尾号。常规搜索可直接使用已配置的凭据。
