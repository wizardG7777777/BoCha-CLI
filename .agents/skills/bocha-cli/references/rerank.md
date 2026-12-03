# 重排已有文本

```sh
bocha rerank --stdin --output json <<'JSON'
{"query":"退款多久到账？","documents":["工作日内可申请退款。","退款通常在三个工作日内原路到账。","发货后可查物流。"],"top_n":2,"return_documents":true}
JSON
```

`documents` 是 1–50 个字符串的数组。Jev 请求或 Web Search 的整份响应不能直接作为重排输入。有 JSON 文件时可用 `bocha rerank --input request.json --output json`。`top_n` 是请求体字段，可取 1 到候选数，省略时返回全部；`model` 默认 `gte-rerank`。

按返回顺序读取 `data.results[]`。每项的 `index` 从 0 开始，映射回**调用方原数组**；`relevance_score` 表示与查询的相关性。需要服务端附带原文时设置 `return_documents: true` 并读 `document.text`。如果原数据有自己的 ID，提交前保留与数组位置的对应关系。超过 50 条时先缩小候选集，分批结果没有跨批排序约定。
