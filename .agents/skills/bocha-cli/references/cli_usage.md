# cli_usage · BochaCLI 命令目录

| 要调用的命令 | 打开哪份文档 | 文档中的关键内容 |
| --- | --- | --- |
| `bocha web search` | [网页搜索](web_search.md) | 网页与图片、时间和站点过滤、长摘要、搜索后重排 |
| `bocha ai search` | [AI 搜索](ai_search.md) | 只取来源、生成回答、消费 SSE 和 JSONL |
| `bocha rerank` | [已有文本重排](rerank.md) | JSON 输入、候选数、原始索引和分数 |
| `bocha jev decide`、`bocha jev models` | [Jev 决策与模型](jev.md) | 共享上下文、多问题、等级分和概率 |
| `bocha auth set`、`bocha auth status`、`bocha auth unset`、`bocha balance` | [凭据与余额](account.md) | 密钥优先级、在线验证、系统存储和金额 |

如果同一需求看似可以用两个命令完成，先看[任务选型示例](best_practise.md)。

## 输入和输出约定

- 搜索接收一个查询参数或 `--stdin` 的 UTF-8 查询文本。传入多行仍算一次查询。`rerank` 和 `jev decide` 从 `--input <文件>` 或 `--stdin` 读取一个 JSON 对象。下文的 here-document 示例适用于 Bash/zsh；其他 shell 可将同一 JSON 存成 UTF-8 文件后使用 `--input`。
- 普通业务调用选 `--output json` 得到一个完整对象。流式 AI 选 `--stream --output jsonl` 得到每个事件一行 JSON。`--raw` 提供原始响应体，与显式 `--output`、网页 `--rerank` 互斥。`auth status` 支持文本或 JSON，`auth set` 和 `auth unset` 使用文本。
- `--output-file <路径>` 将结果写到目标文件，命令成功后才替换，stdout 留空。读取文件前先检查**本次**退出码，失败后原有文件仍可能存在。
- 退出码 `0` 表示命令成功，结果可以为空。退出码 `2` 表示用法、输入或本地配置有误，先修正参数或凭据。退出码 `1` 时根据 stderr 判断网络、服务、响应或本机 I/O 问题。`auth status` 即使返回非零，也可能在 stdout 给出诊断 JSON。
- 远程步骤默认 `--timeout 60s`、`--max-retries 0`。临时限流等场景可将额外尝试设为 1–3。读取 AI 流中断时，已输出事件可能只是部分结果。
