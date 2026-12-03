# AI 搜索与流式回答

```sh
bocha ai search "杭州有哪些公共博物馆？" --count 5 --output json
bocha ai search "杭州今天天气" --answer=false --output json
bocha ai search "杭州为什么有梅雨季？" --stream --output jsonl
```

默认返回一次完整响应，`answer` 默认为真。`--answer=false` 适合只取参考源和实际命中的模态卡。`--count` 范围 1–50，默认 10；站点过滤用 `--include`；`--freshness` 支持 `noLimit`、`oneDay`、`oneWeek`、`oneMonth`、`oneYear`。需要排除站点或按任意日期区间检索网页时使用[网页搜索](web_search.md)。

**一次性 JSON。** 遍历顶层 `messages[]`。按 `type` 区分 `source`、`answer`、`follow_up`。回答的 `content` 是文本；网页、图片和卡片的 `content` 常是 JSON 编码的字符串，读取内部字段时再解码一层。保留未知 `content_type` 和原始内容；有卡片时再提取卡片字段。

**流式 JSONL。** 按到达顺序读取每行的 `event`。对 `message` 读取 `message.type` 和 `message.content`；`seq_id` 可重复，不同类型还会复用 `index`。单条消息的 `is_finish` 只标记该消息结束。整个请求以 `done` 完成；若遇到 `error` 或提前 EOF，命令以 1 退出，将已读内容标明为部分结果。抓取原始 SSE 使用 `--stream --raw`。
