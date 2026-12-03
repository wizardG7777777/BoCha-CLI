# 博查 Web Search API：Go CLI 开发参考

> 来源：https://docs.bocha.cn/api/web-search  
> 官方源文档更新时间：2026-09-28  
> 完整原文见 `web-search-api.original.md`，本文件只保留 Web Search 的 CLI 开发细节。  
> 全部原生 API、博查 MCP 对照和项目级验收范围见 `bocha-cli.api-and-mcp.md`。

## 1. 接口与认证

- 方法：`POST`
- 地址：`https://api.bocha.cn/v1/web-search`
- 请求头：
  - `Authorization: Bearer <API_KEY>`
  - `Content-Type: application/json`
- API Key 在博查 AI 开放平台的“API KEY 管理”中创建。
- 首次使用 BochaCLI 时用 `bocha auth set` 将密钥保存到当前用户的系统凭据库。`bocha auth status` 查看生效来源和尾号，`bocha auth status --verify` 联网验证。临时任务和 CI 可注入优先级更高的 `BOCHA_API_KEY`。[密钥存储与优先级](bocha-cli.api-and-mcp.md#首次配置与密钥存储)

```bash
# 此 cURL 示例从已配置的进程环境变量 BOCHA_API_KEY 取值

curl --request POST 'https://api.bocha.cn/v1/web-search' \
  --header "Authorization: Bearer ${BOCHA_API_KEY}" \
  --header 'Content-Type: application/json' \
  --data '{
    "query": "阿里巴巴2024年的ESG报告",
    "freshness": "noLimit",
    "summary": true,
    "count": 10
  }'
```

## 2. 请求参数

| 字段 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `query` | string | 是 | 无 | 搜索关键词或语句。 |
| `freshness` | string | 否 | `noLimit` | 时间范围，见下方允许值。 |
| `summary` | boolean | 否 | `false` | 是否在网页结果中返回文本摘要。 |
| `include` | string | 否 | 空 | 只搜索指定根域名或子域名；多个域名用英文逗号或 `\|` 分隔，最多 100 个。 |
| `exclude` | string | 否 | 空 | 排除指定根域名或子域名；分隔规则和数量上限同 `include`。 |
| `count` | integer | 否 | `10` | 请求返回数量，范围 `1`–`50`；实际数量可能更少。 |

`freshness` 支持：

- `noLimit`：不限时间，官方推荐。
- `oneDay`：一天内。
- `oneWeek`：一周内。
- `oneMonth`：一个月内。
- `oneYear`：一年内。
- 单日：`YYYY-MM-DD`，例如 `2025-04-06`。
- 日期范围：`YYYY-MM-DD..YYYY-MM-DD`，例如 `2025-01-01..2025-04-06`。

注意：官方说明指定时间范围可能导致没有相关结果。

### 分页待确认

简介称接口“支持按分页获取更多结果”，但当前请求参数表和 OpenAPI YAML 均未定义 `page`、`offset` 或游标字段。实现 CLI 时不要自行猜测分页协议；应先通过官方更新文档或实际接口验证。

## 3. 成功响应结构

成功响应外层结构：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `code` | integer | 成功示例为 `200`。 |
| `log_id` | string | 请求日志 ID，排查问题时应保留。 |
| `msg` | string \| null | 消息提示。 |
| `data` | object | 搜索结果。 |

`data` 结构：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `_type` | string | 示例为 `SearchResponse`。 |
| `queryContext` | object | 查询上下文。 |
| `webPages` | object | 网页结果。 |
| `images` | object | 图片结果。 |
| `videos` | object \| null | 当前 Web Search 不返回视频结果。 |

### QueryContext

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `originalQuery` | string | 原始搜索词。 |

### WebPages

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `webSearchUrl` | string | 网页搜索 URL，示例中可能为空字符串。 |
| `totalEstimatedMatches` | integer | 估计匹配总数；Go 中建议使用 `int64`。 |
| `value` | array | 网页结果数组。 |
| `someResultsRemoved` | boolean | 是否有结果被安全过滤。 |

网页结果 `value` 的字段：

| 字段 | 文档类型 | 说明 |
| --- | --- | --- |
| `id` | string \| null | 排序 ID。 |
| `name` | string | 标题。 |
| `url` | string | 原始 URL。 |
| `displayUrl` | string | 展示 URL，文档称其为 URL decode 后的格式。 |
| `snippet` | string | 简短描述。 |
| `summary` | string | 文本摘要；仅请求 `summary=true` 时出现。 |
| `siteName` | string | 网站名称。 |
| `siteIcon` | string | 网站图标 URL。 |
| `datePublished` | string | 发布时间，示例带 `+08:00` 时区。 |
| `dateLastCrawled` | string | 兼容性字段，实际语义和时间格式见下方注意事项。 |
| `cachedPageUrl` | string \| null | 缓存页 URL。 |
| `language` | string \| null | 网页语言。 |
| `isFamilyFriendly` | boolean \| null | 是否家庭友好。 |
| `isNavigational` | boolean \| null | 是否导航性页面。 |

### Images

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string \| null | 图片结果 ID。 |
| `readLink` | string \| null | 读取链接。 |
| `webSearchUrl` | string \| null | 图片搜索 URL。 |
| `isFamilyFriendly` | boolean \| null | 是否家庭友好。 |
| `value` | array | 图片结果数组。 |

图片结果 `value` 的字段：

| 字段 | 文档类型 | 说明 |
| --- | --- | --- |
| `webSearchUrl` | string \| null | 图片搜索 URL。 |
| `name` | string \| null | 图片名称。 |
| `thumbnailUrl` | string | 缩略图 URL。 |
| `datePublished` | string \| null | 发布时间。 |
| `contentUrl` | string | 原图 URL。 |
| `hostPageUrl` | string | 图片所在网页 URL。 |
| `contentSize` | string \| null | 内容大小。 |
| `encodingFormat` | string \| null | 编码格式。 |
| `hostPageDisplayUrl` | string \| null | 图片所在网页的展示 URL。 |
| `width` | integer | 宽度。 |
| `height` | integer | 高度。 |
| `thumbnail` | object \| null | 缩略图尺寸，包含 `width`、`height`。 |

### Videos

文档保留了视频相关结构，但明确说明当前 Web Search API 不返回视频，`videos` 为 `null`。需要视频搜索时应改用 AI Search API。

视频模型字段包括：`webSearchUrl`、`name`、`description`、`thumbnailUrl`、`publisher`、`creator`、`contentUrl`、`hostPageUrl`、`encodingFormat`、`hostPageDisplayUrl`、`width`、`height`、`duration`、`motionThumbnailUrl`、`embedHtml`、`allowHttpsEmbed`、`viewCount`、`thumbnail`、`allowMobileEmbed`、`isSuperfresh`、`datePublished`。

当前 CLI 的 Web Search 实现只需保留可空的扩展位置，不应把视频结果当作可用能力。

## 4. 时间与空值处理

- 优先使用 `datePublished`。
- 官方指出 `dateLastCrawled` 的 `Z` 后缀并不表示 UTC；例如 `2025-02-23T08:18:30Z` 实际要表达北京时间 `2025-02-23T08:18:30+08:00`。
- Go 中若直接按 RFC3339 解析 `dateLastCrawled`，会把时间错误地解释为 UTC。需要保留原字符串或按官方规则做专门转换。
- 官方示例中大量声明为字符串、数字或布尔的字段实际返回 `null`。Go 模型应根据真实响应使用指针、`json.RawMessage` 或专门的可空类型，避免解码失败。
- `summary` 可能因未请求而缺失；CLI 输出时应区分“未请求/未返回”和空摘要。

## 5. 错误处理

| HTTP 状态 | 示例消息 | 原因与处理 |
| --- | --- | --- |
| `400` | `Missing parameter query` | 缺少 `query`；本地校验后修正请求。 |
| `400` | `The API KEY is missing` | 缺少 `Authorization` 请求头。 |
| `401` | `Invalid API KEY` | API Key 无效；提示重新配置。 |
| `403` | `You do not have enough money` | 余额不足；提示前往开放平台充值。 |
| `429` | `You have reached the request limit` | 达到频率限制；降低请求频率。官方称限制与累计充值金额有关。 |
| `500` | 非固定 | 服务端异常；保留 `log_id` 供排查。 |

错误响应示例使用以下结构：

```json
{
  "code": "400",
  "message": "Missing parameter query",
  "log_id": "c66aac17eab1bb7e"
}
```

注意成功响应的 `code` 是数字，错误示例的 `code` 是字符串；成功消息字段为 `msg`，错误消息字段为 `message`。Go 客户端应先依据 HTTP 状态码分流，再解码对应结构，不要假设所有响应共享完全相同的 JSON 类型。

## 6. 最小响应示例

```json
{
  "code": 200,
  "log_id": "d71841ad20095f61",
  "msg": null,
  "data": {
    "_type": "SearchResponse",
    "queryContext": {
      "originalQuery": "阿里巴巴2024年的esg报告"
    },
    "webPages": {
      "webSearchUrl": "",
      "totalEstimatedMatches": 8912791,
      "value": [
        {
          "id": null,
          "name": "阿里巴巴发布2024年ESG报告",
          "url": "https://www.alibabagroup.com/document-1752073403914780672",
          "displayUrl": "https://www.alibabagroup.com/document-1752073403914780672",
          "snippet": "阿里巴巴集团发布《2024财年环境、社会和治理（ESG）报告》……",
          "siteName": "www.alibabagroup.com",
          "dateLastCrawled": "2024-07-22T00:00:00Z",
          "cachedPageUrl": null,
          "language": null,
          "isFamilyFriendly": null,
          "isNavigational": null
        }
      ],
      "someResultsRemoved": true
    },
    "videos": null
  }
}
```

完整的网页、图片响应示例保留在原始文档中。

## 7. Go CLI 实现建议

- 使用 `net/http` 和 `encoding/json` 即可实现基础客户端，不需要 MCP。
- 为请求参数设置本地校验：非空 `query`、`count` 范围、日期格式和域名数量。
- 默认不输出认证请求头；错误信息保留 HTTP 状态和 `log_id`，隐藏 API Key。
- `--max-retries` 默认 0。显式开启后，按项目规范对 `429` 和可重试的 `5xx` 有限退避。搜索成功后的重排可单独重试。余额不足、无效密钥或参数错误直接返回。具体参数与退出码见[项目命令约定](bocha-cli.api-and-mcp.md#4-v1-命令与输入输出约定)。
- 原文中的 OpenAPI YAML 可用于核对模型，但未覆盖 `include`、`exclude`，且没有完整描述所有空值情况，不宜不经修订直接用于生成客户端。
