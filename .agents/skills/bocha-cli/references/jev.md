# Jev 结构化决策

`bocha jev models --output json` 列出 Jev 模型及兼容别名，读取顶层 `models[]`。已有决策任务时可直接提交，省略 `model` 即使用服务默认值。

```sh
bocha jev decide --stdin --output json <<'JSON'
{
  "state": "用户留言：订单已经退货，请问什么时候能收到退款？",
  "questions": {
    "department": {"type":"choice","criteria":{"billing":"付款与退款","shipping":"发货与物流"}},
    "urgency": {"type":"score","instructions":"按用户表达的紧迫程度判断","criteria":["低","中","高"]},
    "asks_about_refund": {"type":"noul","instructions":"用户是否在询问退款？"}
  }
}
JSON
```

`state` 可为字符串、对象或数组。一份请求可含 1–32 个问题，通过 `answers.<问题ID>` 取回各自的答案。JSON 文件可通过 `--input request.json` 提交。

| 类型 | 如何给候选 | 如何读结果 |
| --- | --- | --- |
| `choice` | 对象，2–255 个候选 ID | `answers.department.choice` 是选中的 ID，`probabilities` 给出候选概率。 |
| `score` | 数组，1–10 个由低到高排列的等级 | `answers.urgency.score` 是从零开始的等级索引的概率加权平均。示例中的三个等级对应 0、1、2。 |
| `noul` | 用 `instructions` 描述待判断条件，可省略 `criteria` | `answers.asks_about_refund.noul` 是条件为真的概率；需要布尔结果时应用业务阈值。 |

总候选数上限 1024，每个 Noul 计 2 个。请求体上限 256 KiB。用量在顶层 `usage`，需诊断时再读 `metadata`。
