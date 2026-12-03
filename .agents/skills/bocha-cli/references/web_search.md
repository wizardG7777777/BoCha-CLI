# 网页搜索

```sh
bocha web search "Go 发布说明" --include go.dev --freshness "2025-01-01..2025-12-31" --summary --count 5 --output json
```

- `--count` 默认 10，可填 1–50。返回数量可能更少。当前 CLI 只请求一页。
- `--freshness` 默认 `noLimit`。可用 `oneDay`、`oneWeek`、`oneMonth`、`oneYear`、单日 `YYYY-MM-DD` 或闭区间 `YYYY-MM-DD..YYYY-MM-DD`。
- `--include`、`--exclude` 可重复，也可用逗号分隔。两项各支持最多 100 个域名。
- 网页在 `data.webPages.value`。取 `name`、`url`、`datePublished`、`snippet`；开启 `--summary` 时优先读可用的 `summary`。图片在 `data.images.value`，原图用 `contentUrl`，引用来源页用 `hostPageUrl`。集合或字段可能为空。

## 搜索后重排

```sh
bocha web search "退款多久到账" --count 20 --summary --rerank --output json
```

候选文本由标题和摘要组成。仅用 `--rerank` 时采用短描述，加 `--summary` 后优先采用长摘要。至少两条有可用文本的网页才调用重排服务。图片顺序保持原样。

| `rerank.status` | 如何解释 `data.webPages.value` |
| --- | --- |
| `applied` | 网页已按重排结果排列，可直接取前几条。`rerank.results[].index` 指向**重排前**的网页位置。 |
| `skipped` | 候选不足，保留搜索顺序。 |
| `failed` | 搜索成功，重排失败，保留搜索顺序。此时退出码仍为 0，诊断在 stderr。 |
