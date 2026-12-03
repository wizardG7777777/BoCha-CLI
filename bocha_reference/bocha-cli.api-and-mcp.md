# Bocha CLI：原生 API 与 MCP 替代能力清洗文档

## 1. 清洗目标

本项目的核心不是复刻一个 MCP 客户端，而是使用 Go 直接调用博查原生 API，形成博查官方 MCP 的功能超集：

1. 覆盖本设计所列的博查 API 操作。
2. 保留完整结构化响应，不把结果过早压缩成纯文本。
3. 同时提供人类可读输出和适合脚本、Agent、管道使用的 JSON / JSONL。
4. 补齐官方 MCP 未暴露的参数、流式响应、账户查询、结构化决策和语义重排能力。
5. API Key 只通过环境变量或安全凭据来源读取，不进入源码、URL、日志和错误输出。

主要原文依据：

- `docs/api/web-search.md` 与 `docs/api-reference/web-search.md`
- `docs/api/ai-search.md` 与 `docs/api-reference/ai-search.md`
- `docs/api/bocha-jev.md` 与 `docs/api-reference/bocha-jev.md`
- `docs/api/fund-remaining.md` 与 `docs/api-reference/fund-remaining.md`
- [博查飞书 Semantic Reranker API](https://bocha-ai.feishu.cn/wiki/LHwfwDUGeihkJ2kOlj2cccuNndh)
- `docs/tools/mcp.md`
- 官方 MCP 仓库：https://github.com/BochaAI/bocha-search-mcp
- `docs/error-codes.md`、`docs/pricing.md`、`docs/changelog.md`

第三方平台集成、账户 FAQ、营销介绍和已下线模态卡的详细展示不再作为清洗重点。

## 2. 公开 API 功能范围

本设计覆盖以下 **6 个 API 操作**。

| 能力 | 方法与地址 | CLI 覆盖目标 |
| --- | --- | --- |
| 网页搜索 | `POST https://api.bocha.cn/v1/web-search` | 全部请求参数、网页与图片结构化结果、摘要、站点过滤 |
| AI 搜索 | `POST https://api.bocha.cn/v1/ai-search` | 全部请求参数、非流式与 SSE、回答、追问、参考源、模态卡 |
| 语义重排 | `POST https://api.bocha.cn/v1/rerank` | 重排调用方提供的文本，也可在网页搜索后自动重排结果 |
| Jev 结构化决策 | `POST https://jev.bocha.cn/v1/systemone` | Choice、Score、Noul、多问题共享上下文、用量与元数据 |
| Jev 模型列表 | `GET https://jev.bocha.cn/v1/models` | 查询实际模型及兼容别名 |
| 余额查询 | `GET https://api.bocha.cn/v1/fund/remaining` | 余额、成功状态和毫秒时间戳 |

### 当前实现范围之外的能力

- **Agent Search** 的[飞书接口文档](https://bocha-ai.feishu.cn/wiki/BQWUwIzPHibJyNkZocfcgQ0QnJ3)标明已结束内测邀请。
- **DeepSeek Search 与 DeepSeek Fetch** 属于博查接入的 DeepSeek 上游服务，排除在本设计范围外。
- **Web Search 视频**：当前文档明确说明 `videos` 为 `null`，需要视频能力时使用 AI Search。
- **AI Search 模态卡 V1**：已下线；只需保留历史类型识别，不为其编写新的专用渲染器。

## 3. 官方 MCP 对照与升级点

官方 MCP 当前公开两个工具：

- `bocha_web_search`
- `bocha_ai_search`

当前 Streamable HTTP 地址为 `https://mcp.bochaai.com/mcp`，使用相同的 Bearer API Key。历史资料还记录了本地 Python 包和 `https://mcp.bocha.cn/sse`，这些属于接入方式，不是 CLI 必须依赖的能力。

### MCP 已覆盖能力

| 工具 | 文档公开参数 | 输出 |
| --- | --- | --- |
| `bocha_web_search` | `query`、`freshness`、`count` | 标题、URL、描述、发布日期、站点名称等文本 |
| `bocha_ai_search` | `query`、`freshness`、`count` | 网页文本结果及结构化模态卡的文本表示 |

### CLI 应形成的增量

| 能力 | 官方 MCP 文档 | 新 CLI |
| --- | --- | --- |
| Web 长摘要 `summary` | 未暴露 | 支持 |
| Web 排除站点 `exclude` | 未暴露 | 支持 |
| Web / AI 包含站点 `include` | 未暴露 | 支持 |
| AI 是否生成答案 `answer` | 未暴露 | 支持 |
| AI SSE `stream` | 未暴露 | 支持实时文本及 JSONL 事件 |
| 原始完整 JSON | 未提供 | 支持保存，避免字段丢失 |
| 图片、视频、模态卡原始结构 | 主要转为文本 | 保留原始结构，同时提供可读摘要 |
| 独立语义重排 | 未提供 | 接收自有文本，也可在网页搜索后自动重排 |
| Jev 决策与模型列表 | 未提供 | 支持 |
| 余额查询 | 未提供 | 支持 |
| Shell 管道与脚本集成 | 需要 MCP 宿主 | 原生支持 stdin、stdout、退出码和输出文件 |
| 可测试性与诊断 | 由 MCP 宿主控制 | 明确超时、重试、日志 ID、请求 ID 和脱敏错误 |

因此，CLI 的“升级版替代”主要体现在**直接 API 覆盖、无信息损失的输出、流式控制和自动化能力**，而不是在本地再实现一层相同的 MCP 文本包装。

## 4. v1 命令与输入输出约定

本节规定 BochaCLI 对调用方提供的行为。第 5–9 节记录各接口的字段和限制，第 11 节列出构建后的验收条件。

```text
bocha web search (<query> | --stdin) [flags]
bocha ai search (<query> | --stdin) [flags]
bocha rerank (--input request.json | --stdin) [flags]
bocha jev decide (--input request.json | --stdin) [flags]
bocha jev models [flags]
bocha balance [flags]
bocha auth set [--stdin]
bocha auth status [--verify] [--output text|json]
bocha auth unset
```

### 命令职责

| 命令 | 输入和专用选项 | 一次执行的工作 |
| --- | --- | --- |
| `web search` | 查询文本，可加 `--freshness`、`--summary`、`--include`、`--exclude`、`--count`、`--rerank` | 搜索网页，保留随响应返回的图片。显式开启重排且候选足够时，追加一次重排。 |
| `ai search` | 查询文本，可加 `--freshness`、`--include`、`--count`、`--answer`、`--stream` | 一次 AI Search 获取参考源、可选回答和追问。卡片与视频按上游实际命中展示。 |
| `rerank` | 一个 JSON 对象，含查询和调用方提供的候选文本 | 一次重排，按返回顺序给出候选的原始索引和分数。 |
| `jev decide` | 一个 JSON 对象，含共享上下文及按 ID 命名的问题 | 一次决策请求可混用 Choice、Score、Noul。 |
| `jev models` | 无业务输入 | 获取当前账号可访问的 Jev 服务返回的模型列表。 |
| `balance` | 无业务输入 | 获取当前账户的人民币余额和查询时间。 |
| `auth` | `set`、`status`、`unset` | 保存、识别和移除本机密钥。`status --verify` 复用余额接口验证当前生效的密钥。 |

六个一级命令为 `web`、`ai`、`rerank`、`jev`、`balance`、`auth`。其中五个提供业务功能，`auth` 负责凭据。博查 API 操作仍为第 2 节所列六项。`bocha --help`、各组及叶命令的 `--help` 均可离线查看。单独运行 `web`、`ai`、`jev`、`auth` 显示本组用法。

### 输入

- 搜索接受一个查询参数，或用 `--stdin` 将整个 UTF-8 文本作为一次查询。多行仍是同一查询。去除首尾空白后为空、同时指定两个来源或缺少来源，均为用法错误。
- `rerank` 和 `jev decide` 从 `--input <path>` 或 `--stdin` 读取恰好一个 JSON 对象。拒绝两个来源、空输入、尾随的第二个 JSON 值以及字段类型错误。布尔开关支持显式赋值，如 `--answer=false`。
- 站点选项支持重复传入，按顺序合并为接口的一个字符串。也可直接提供逗号或竖线分隔的值。使用竖线时在 shell 中加引号。按每个选项各自的域名数校验上限。
- 业务命令与 `auth status --verify` 使用同一套凭据选择规则，优先取 `BOCHA_API_KEY`，其次取当前用户的系统凭据库。缺少凭据时，在联网前提示运行 `bocha auth set` 或设置环境变量。首次使用、存储位置及覆盖规则见第 10 节。

### 输出

| 调用 | 默认或 `--output text` | `--output json` | `--output jsonl` | `--raw` |
| --- | --- | --- | --- | --- |
| 非流式单接口业务调用 | 命令专属文本 | 一个完整上游 JSON 对象，保留未知字段 | 用法错误 | 原始响应体 |
| `web search --rerank` | 按最终顺序展示网页 | 搜索对象加顶层 `rerank`，详见第 5 节 | 用法错误 | 用法错误 |
| `ai search --stream` | 按接收顺序实时展示 | 用法错误 | 每个 SSE 数据事件一行 JSON | 原始 SSE 响应体 |
| `auth status`（含 `--verify`） | 生效来源、密钥尾号和验证状态 | 第 10 节定义的脱敏状态对象 | 用法错误 | 用法错误 |
| `auth set`、`auth unset` | 本机操作结果及环境变量覆盖提示 | 用法错误 | 用法错误 | 用法错误 |

`--raw` 与显式的 `--output` 互斥。JSON 的缩进、空白和键顺序可变化，原始响应体保留字节内容。输出格式和输出目的地均由调用方选择，接入管道不改变默认格式。`--no-color` 关闭文本颜色，机器格式始终无颜色。

结果默认写 stdout，诊断写 stderr。`--output-file <path>` 把同一结果写入文件，stdout 留空。先写同目录临时文件，仅在命令成功后替换目标。流式 stdout 可观察到中断前的事件，文件模式只交付成功完成的结果。

### 退出状态

| 退出码 | 调用方可据此判断 |
| --- | --- |
| `0` | 命令成功，包括离线查询得出“未配置”、合法空结果，以及第 5 节约定的搜索成功、重排跳过或失败。 |
| `2` | 命令、参数、选项组合、输入格式或本地凭据配置有误。 |
| `1` | 输入输出文件或系统凭据库操作失败、网络或服务错误、响应不完整，或独立重排失败。 |

对非流式业务调用失败，文本和 JSON 模式只在 stderr 输出诊断，携带可取得的 HTTP 状态和追踪 ID。`--raw` 写 stdout 时也可保留服务端实际返回的错误体，退出码仍反映失败。`auth status` 的诊断输出见第 10 节。流式错误见第 6 节。

## 5. Web Search 清洗规范

### 请求参数

| 参数 | 类型 | 必填 | 默认值与限制 |
| --- | --- | --- | --- |
| `query` | string | 是 | 非空搜索词。 |
| `freshness` | string | 否 | 默认 `noLimit`；支持 `oneDay`、`oneWeek`、`oneMonth`、`oneYear`、单日 `YYYY-MM-DD`、范围 `YYYY-MM-DD..YYYY-MM-DD`。 |
| `summary` | boolean | 否 | 默认 `false`；为 `true` 时返回网页长摘要。 |
| `include` | string | 否 | 根域名或子域名，逗号或 `\|` 分隔，当前文档上限 100 个。 |
| `exclude` | string | 否 | 规则同 `include`，用于排除站点。 |
| `count` | integer | 否 | 默认 10，范围 1–50；实际返回可能更少。 |

`query` 中也可使用 `site:` 限定范围，但 CLI 应优先提供显式 `include` / `exclude` 参数。

当前文档的 100 域名上限优先于 2025-04-24 更新记录中的旧上限 20。

### 响应必须保留的内容

- 外层：`code`、`log_id`、`msg`、`data`。
- 查询上下文：`originalQuery`。
- 网页集合：`webSearchUrl`、`totalEstimatedMatches`、`someResultsRemoved`、`value`。
- 网页条目：标题、原始和展示 URL、`snippet`、可选 `summary`、站点名称与图标、发布时间、缓存页、语言及安全/导航标记。
- 图片集合与图片条目：缩略图、原图、来源页、尺寸、编码、文件大小等。
- `videos`：保留可空字段，不伪装成可用视频搜索。

### 实现注意事项

- `datePublished` 是首选时间字段。
- `dateLastCrawled` 虽带 `Z`，官方说明其实际语义为 UTC+8 时间；不能直接当 UTC 使用。
- 示例证明多个字段可能返回 `null`，Go 模型需要处理可空值，不能仅按声明为非空字符串或布尔值解码。
- 简介提到分页，但请求参数和 OpenAPI 都没有分页字段；分页协议仍是待确认项。
- 原文内嵌 OpenAPI YAML 曾缺少部分参数；以当前 `docs/api-reference/web-search.md` 中的完整定义为优先参考。

Web 的详细字段说明继续保留在 `web-search-api.cli.md`，本节规定它在整个 CLI 中的覆盖要求。

文本按网页结果顺序展示标题、URL、可用的发布时间和摘要，图片另列来源页与原图链接。网页为空时仍展示已有图片。所有集合均为空时显示“无搜索结果”并以 0 退出。`--count` 控制单次请求的候选数，v1 不提供翻页选项或自动补足结果。

### 网页结果自动重排

`bocha web search "退款多久能到账" --count 20 --rerank --output json`

- `--rerank` 默认关闭。开启后，CLI 使用原搜索词和 `gte-rerank` 自动执行第二阶段排序。一次正常的搜索加重排会发起两次独立 API 调用，重排单独计费。`--count` 仍控制搜索候选数量，重排保留全部网页结果。
- 只处理 `data.webPages.value`。单独传 `--rerank` 时维持 `summary=false`，候选文本取标题和 `snippet`。加 `--summary` 时请求长摘要，优先使用标题和 `summary`，缺少长摘要则回退 `snippet`。标题和选中的摘要只保留非空部分，用换行连接。两者都为空时，将该网页保留在已排序网页之后，这类网页之间维持原顺序。可排序候选少于两条时跳过第二个请求并保持原顺序。
- 用重排响应的 `index` 映射回原网页条目，保留其完整字段。图片和其他搜索数据保持上游响应的值和顺序。仅在开启 `--rerank` 时，JSON 输出增加顶层 `rerank`，其中 `status` 为 `applied`、`skipped` 或 `failed`。成功时记录重排的 `model`、`log_id` 和按重排顺序排列的 `results`，每项含原搜索列表的零基 `index` 和 `relevance_score`。文本输出按重排后的顺序展示。
- 重排超时、请求失败或响应索引缺失、重复、越界时，输出原搜索结果并保持原顺序，stderr 提示重排失败，JSON 用 `status: "failed"` 标记，退出码仍表示搜索成功。搜索失败时直接按搜索错误退出。`--raw` 与 `--rerank` 同时传入时，在发出请求前报参数错误。

## 6. AI Search 清洗规范

### 请求参数

| 参数 | 类型 | 必填 | 默认值与限制 |
| --- | --- | --- | --- |
| `query` | string | 是 | 用户搜索内容。 |
| `freshness` | string | 否 | 当前原生 API 参考声明 `noLimit`、`oneDay`、`oneWeek`、`oneMonth`、`oneYear`。 |
| `include` | string | 否 | 限定站点，逗号或 `\|` 分隔，最多 100 个；也支持在查询中使用 `site:`。 |
| `count` | integer | 否 | 默认 10，范围 1–50；实际返回可能更少。 |
| `answer` | boolean | 否 | 默认 `true`；为 `false` 时不返回大模型答案和追问。 |
| `stream` | boolean | 否 | 默认 `false`；为 `true` 时返回 `text/event-stream` SSE。 |

当前 AI Search 原生 API 文档没有 `exclude`，不要从 Web Search 复制该参数。

默认请求回答并一次返回。只查来源可用 `bocha ai search "杭州天气" --answer=false`。文本模式展示网页标题与 URL、图片或视频来源、卡片类型与内容。开启回答时一并展示 Markdown 答案和追问。没有来源时仍展示实际返回的其他消息。未知卡片用类型和内容展示，内容无法二次解码时保留原字符串。

部分 MCP 历史资料称 AI Search 的 `freshness` 支持单日和日期范围，但当前原生 API 参考只列出五个枚举值。CLI 在未验证前应以原生 API 参考为准，并把该差异记录为待确认项。

### 非流式响应

顶层字段：

- `code`：成功为整数 `200`。
- `log_id`：请求追踪 ID。
- `conversation_id`：会话 ID。
- `msg`：状态信息，可能为 `null`。
- `messages`：完整消息数组。

### 统一 Message 模型

| 字段 | 说明 |
| --- | --- |
| `role` | `user` 或 `assistant`。 |
| `type` | `source`、`answer` 或 `follow_up`；无搜索结果时可能没有 `source`。 |
| `content_type` | `text`、`webpage`、`image`、`video`、`douyin` 或模态卡类型。 |
| `content` | 文本或 **JSON 编码后的字符串**。 |

关键规则：

- `type=answer` 的内容为 Markdown 文本。
- `content_type != text` 时，`content` 通常需要再执行一次 JSON 解码。
- 解码后必须同时保留原始 `content`，避免模态卡或未知新类型丢失信息。
- 没有搜索结果、空对象和空数组都属于可能需要兼容的响应。
- 抖音结果自 2024-11-13 起不再提供部分原始播放数据；CLI 只保留实际返回内容，不承诺恢复缺失字段。

### SSE 流式响应

按 SSE 事件边界读取数据。每个含数据的事件携带一个 JSON 对象。

| `event` | 含义 | CLI 处理 |
| --- | --- | --- |
| `message` | 增量消息 | 按到达顺序输出，保留 `type`、`content_type`、`index`、`seq_id`。 |
| `done` | 整个流正常结束 | 完成输出并正常退出。 |
| `error` | 流式错误 | 读取 `error_information.code` 和 `msg`，输出错误并非零退出。 |

字段要求：

- `conversation_id`：关联本次会话。
- `seq_id`：文档描述为整个流中从 0 开始的事件序号。
- `index`：文档描述用于识别同一条消息的增量。
- `is_finish`：只表示当前一条消息完成，**不代表整个响应结束**；整个响应以 `done` 为准。

官方同页示例中，多条网页、图片和回答事件均有 `seq_id=0`，网页和图片还复用了相同的 `index`。v1 按到达顺序输出，禁止按这些值去重或仅按 `index` 拼接内容。文本模式实时写出回答片段，来源和追问按其类型展示。JSONL 每行保留一个完整事件，包含未知类型、`done` 和 `error`。在 `done` 之前遇到 EOF 或遇到无法解析的事件，保留 stdout 已写出的部分，向 stderr 报告流未完成，以 1 退出。原始 SSE 也按终止事件判定退出状态。

### 模态卡 V2

当前文档列出 24 种 V2 类型：

- 百科：`baike_lite_v2`、`baike_common_v2`、`baike_pro_v2`。
- 医疗：`medical_common_v2`、`medical_pro_v2`。
- 天气：`weather_china_v2`、`weather_international_v2`。
- 日历：`calendar_v2`。
- 火车：`train_line_v2`、`train_station_common_v2`、`train_station_pro_v2`。
- 星座与生肖：`star_chinese_zodiac_animal_v2`、`star_chinese_zodiac_v2`、`star_western_zodiac_sign_v2`、`star_western_zodiac_v2`。
- 贵金属：`gold_price_v2`、`gold_price_trend_v2`、`gold_price_futures_trend_v2`。
- 其他：`exchangerate_v2`、`oil_price_v2`、`phone_v2`、`stock_v2`、`car_common_v2`、`car_pro_v2`。

CLI 第一版应为所有类型提供通用 JSON 解码和文本展示，而不是为每种卡建立脆弱的硬编码结构。已知类型可以做增强展示，未知类型必须原样保留。

## 7. Bocha Jev 清洗规范

Jev 是独立域名和独立错误协议，不应强行复用 Web / AI 的响应包装。

### 决策请求

`POST https://jev.bocha.cn/v1/systemone`

顶层字段：

| 字段 | 类型 | 规则 |
| --- | --- | --- |
| `model` | string | 可省略；默认 `bocha-jev-v1`，也接受 `bocha-jev-latest`、`jev-latest`，不接受 `null`。 |
| `state` | string / object / array | 必填共享上下文；根节点不能是数字、布尔值或 `null`。 |
| `questions` | object | 必填，1–32 个自定义问题 ID。 |

每个问题包含：

- `type`：必填，严格为小写 `choice`、`score`、`noul`。
- `instructions`：可省略或为 `null`；支持字符串、对象、数组，字符串最多 8192 字符。
- `criteria`：根据类型提供，规则如下。

| 类型 | `criteria` | 答案字段 |
| --- | --- | --- |
| Choice | 对象，2–255 个候选 ID 与内容 | `choice`、`probabilities`、`confidence` |
| Score | 数组，1–10 个有序等级 | `score`、`probabilities`、`legend`、`confidence` |
| Noul | 可省略或传 `null`。对象仅接受 `false`、`true` 两个键，允许只传一侧 | `noul`，表示为真的概率 |

Score 的 `score` 是从 0 开始的等级索引概率加权平均，不是等级文字中的数字。Noul 不返回布尔值，调用方自行决定阈值。Choice / Score 的 `confidence` 是最高候选概率，不等于正确率。

### 输入限制

- 每请求 1–32 个问题。
- Choice 每问题 2–255 项；Score 每问题 1–10 项。
- 全部问题的候选总数最多 1024，每个 Noul 按 2 个候选计算。
- 原始请求体和规范化请求均最多 256 KiB（262144 字节）。
- 每问题最多 32768 tokens，包含共享 `state`、提示模板、指令及该问题候选。
- 不接受 `stream`、`temperature` 等未定义字段。
- Jev 不生成自然语言，不支持流式输出或会话历史。

### 成功响应

没有 `code`、`msg` 或 `data` 包装，直接返回：

- `model`：实际模型 ID。
- `answers`：按请求问题 ID 组织的答案。
- `usage.input_tokens`：候选展开后的累计输入 token；共享上下文会按候选重复计数。
- `usage.output_tokens`：当前固定为 0。
- `metadata`：`inference_ms`、`cuda_graph_enabled`、`checkpoint_status`、`calibrated`、`confidence_definition` 等。

### 模型列表

`GET https://jev.bocha.cn/v1/models`

返回 `models` 数组，每项包含 `name`、`description`、`release_date`。实际可用模型以该接口为准。

### Jev 错误与追踪

- 错误体使用 `detail`，可能是字符串，也可能是参数错误数组。
- 需要处理 `400`、`401`、`404`、`405`、`406`、`413`、`415`、`422`、`429`、`500`、`502`、`503`、`529`。
- 保存 `X-Bocha-Request-Id`，以及可能存在的 `X-Request-Id`。
- `429`、`503`、`529` 采用有上限的退避，优先遵循 `Retry-After`；`502` 可稍后重试。
- 默认 200 QPS 只是文档默认值，实际以账号配置为准；两个 Jev 接口共享额度。

复杂 Jev 请求以 JSON 文件或 stdin 为主，避免把嵌套对象强行拆成大量 CLI flags。

`decide` 的文本输出每个问题一行，带问题 ID、类型和对应的选择 ID、等级分或真假概率。JSON 输出保留 `answers`、`usage`、`metadata` 及其余上游字段。对可判定的结构、候选数量及原始请求字节数做本地校验。服务端执行的规范化大小与 token 校验以其 `detail` 为准。`models` 只发一次 GET，文本逐项展示名称、描述和发布日期，JSON 保留完整对象。

同一次调用可以同时判断工单类别和是否要求退款。

```bash
printf '%s\n' '{"state":"客户问退款何时到账","questions":{"topic":{"type":"choice","criteria":{"refund":"退款","shipping":"物流"}},"wants_refund":{"type":"noul","instructions":"客户是否明确要求发起退款？"}}}' | bocha jev decide --stdin --output json
```

## 8. 余额查询清洗规范

`GET https://api.bocha.cn/v1/fund/remaining`

成功响应：

```json
{
  "success": true,
  "code": "200",
  "msg": "success",
  "data": {
    "remaining": 10820856.78
  },
  "timestamp": 1739845090213
}
```

注意：

- 这里的成功 `code` 是字符串 `"200"`，与 Web / AI 的整数 `200` 不同。
- `remaining` 单位为元；Go 中建议使用 `json.Number` 或十进制定点处理，避免不必要的浮点显示误差。
- `timestamp` 是毫秒级整数。
- 默认文本以元显示两位小数，如 `余额：12.30 元`。零余额是有效结果。JSON 保留成功标志、字符串状态码、原始金额和毫秒时间戳。CLI 只执行本次余额查询，不由余额推算剩余次数或资源包额度。

## 9. Semantic Reranker 清洗规范

`bocha rerank` 直接调用 `POST https://api.bocha.cn/v1/rerank`，使用博查 API Key。用户或 Agent 用 `--input request.json` 读取文件，或用 `--stdin` 读取管道传入的 JSON 对象。网页搜索的自动重排复用同一个 API 客户端。

```bash
bocha rerank --input request.json --output json
printf '%s\n' '{"query":"退款多久能到账","documents":["退款将在三至五个工作日到账。","退款申请入口在订单详情页。"],"top_n":1}' | bocha rerank --stdin --output json
```

| 请求字段 | 约定 |
| --- | --- |
| `model` | API 必填。CLI 默认填 `gte-rerank`，博查自有中英文型号仍标为邀测。 |
| `query` | 非空查询文本。 |
| `documents` | 1–50 条候选文本，按照传入顺序建立索引。 |
| `top_n` | 可选，省略时返回全部排序结果。CLI 校验范围为 1 到候选数。 |
| `return_documents` | 可选，默认 `false`。需要服务端在结果里附上候选文本时设为 `true`。 |

JSON 输出保留上游的 `code`、`log_id`、`msg` 和 `data`。`data.results` 每项包含原候选数组的零基 `index`、`relevance_score`，以及按请求选项返回的 `document.text`。文本输出显示排序、原索引和分数，有原文时同时显示正文。独立命令失败时使用非零退出码，错误诊断写入 stderr。

调用方提供的文档按原数组位置编号，重复文本也分别保留。返回结果按服务端顺序展示，数量应等于请求的 `top_n`（省略时为候选数），索引须唯一且在输入数组范围内。数量或索引异常视为响应错误。超过 50 条在本地拒绝，分别提交多批得到的分数没有跨批排序约定。

## 10. 统一错误、重试与安全边界

### 不要强行统一响应体

| API | 成功 / 错误特征 |
| --- | --- |
| Web / AI | 成功 `code` 为整数；HTTP 错误通常使用字符串 `code`、`message`、`log_id`。 |
| Rerank | 成功 `code` 为整数，保留 `log_id`，按实际响应读取错误信息。 |
| AI SSE | 错误可能位于 `event=error` 的 `error_information.code` / `msg`。 |
| Jev | 成功无业务包装；错误使用 `detail`，追踪信息主要在响应头。 |
| 余额 | 成功 `code` 为字符串，带 `success` 和 `timestamp`。 |

### 通用 HTTP 处理

`--timeout` 接受带单位的正时长，默认每个 API 步骤 60 秒，包含该步骤内的读取和重试等待。`--max-retries` 默认 0，可设为 0–3 的整数，表示初次请求后允许的额外尝试次数。这两个默认值是 CLI 设计值。下列重试仅在用户开启且时间预算足够时执行。

- `400`：修正参数，不重试。
- `401`：修正 API Key，不重试。
- `403`：Web / AI 通常为余额不足，提示充值，不重试。
- `404` / `405`：检查地址和方法，不重试。
- `429`：限流，降低速率，有限退避并遵循 `Retry-After`。
- `500`、`502`、`503`、`504`，以及 Jev 的 `529` 可有限重试，保留追踪 ID。对于存在 `Retry-After` 的响应，若等待将耗尽该步骤预算，直接报告失败。

网页搜索与重排各自计算尝试次数，第二步只重试重排。POST 已发送后发生断连或读取超时时，服务端是否已处理请求未知，直接报告该步骤失败。AI 流一旦开始接收事件，中途断流或收到 `error` 均直接结束，该次调用不得重新发起搜索。

错误消息中的 `message` 或 `detail` 用于诊断，不作为稳定的程序分支标识；程序分支优先使用 HTTP 状态、接口类型和结构化错误码。

### 首次配置与密钥存储

用户从博查 AI 开放平台的「API KEY 管理」创建密钥。首次使用时依次执行以下命令。根帮助和缺少凭据的报错应提供此入口。[博查快速开始](https://docs.bocha.cn/guides/quickstart.md)

```sh
bocha auth set              # 按提示粘贴密钥，终端不回显
bocha auth status           # 离线查看当前来源和尾号
bocha auth status --verify  # 用当前密钥访问博查，验证余额接口鉴权
```

三个平台共用 `bocha auth set`、`bocha auth status` 和 `bocha auth unset`。Go 端采用 `github.com/zalando/go-keyring` 的 `Set`、`Get`、`Delete`，统一传入服务名 `BochaCLI` 和账户名 `default`。操作系统管理实际存储文件，BochaCLI 通过这两个标识存取凭据。下表按上游 v0.2.8 源码核对。[go-keyring](https://github.com/zalando/go-keyring/tree/v0.2.8)

| 平台 | 凭据由谁保管，以及怎样辨认 |
| --- | --- |
| macOS | 当前用户默认钥匙串中的通用密码项目，服务名 `BochaCLI`、账户名 `default`。可在“钥匙串访问”中搜索 `BochaCLI`。 |
| Windows | 当前用户的 Windows 凭据管理器。在“Windows 凭据”的通用凭据中查找目标名 `BochaCLI:default`。[Windows 后端](https://github.com/zalando/go-keyring/blob/v0.2.8/keyring_windows.go) |
| Linux | 当前用户通过会话 D-Bus 访问 Secret Service，例如 GNOME Keyring。库优先使用 `login` 集合，未找到时尝试默认集合别名。项目按 `service=BochaCLI`、`username=default` 定位。[Linux 后端](https://github.com/zalando/go-keyring/blob/v0.2.8/keyring_unix.go) · [集合选择](https://github.com/zalando/go-keyring/blob/v0.2.8/secret_service/secret_service.go) |

每个操作系统用户有一个本机保存项。CLI 不自动加载项目里的 `.env`，也不向项目目录、用户配置文件或 shell 启动文件写入密钥。在 Linux 服务器、容器或 CI 中，若会话没有可用的 Secret Service，可用服务管理器或 CI 的密钥设置向进程注入 `BOCHA_API_KEY`，随后直接运行 `bocha auth status --verify` 或业务命令。此流程跳过凭据库。`auth set` 遇到不可用的凭据库时，应报告本机保存失败并提示这一用法。

- **保存或更换。** `auth set` 从终端隐藏输入，`auth set --stdin` 便于密码管理器经管道提供单行密钥。允许结尾的换行，拒绝空值、内部空白和多行输入。密钥不作为命令行参数传递。只有完成读取和校验后才替换原保存项。取消或保存失败时保留旧项，且不回退到明文文件。成功表示本机已保存，联网验证由 `--verify` 显式触发。
- **选择生效来源。** 非空的进程环境变量优先，未设置或空字符串时才读取系统凭据库。有值但含空白等格式错误时报告该来源有误。使用环境变量不依赖解锁凭据库。选中的密钥被远端拒绝后沿用该来源报告错误。若环境变量正在覆盖，`set` 仍只替换本机保存项，并提示当前生效来源为 `BOCHA_API_KEY`。
- **查看。** `auth status` 显示生效来源和尾号，例如“环境变量 BOCHA_API_KEY，尾号 …7C92，尚未联网验证”。长度不超过 8 个字符时全部遮盖。环境变量覆盖期间如要单独检查本机保存项，可在 macOS/Linux 运行 `env -u BOCHA_API_KEY bocha auth status`，对父 shell 无影响。
- **删除。** `auth unset` 只移除本机保存项。保存项已不存在也返回成功。环境变量仍生效时提示从其设置位置移除。在当前 Bash/zsh 会话可用 `unset BOCHA_API_KEY`，在当前 PowerShell 会话可用 `Remove-Item Env:BOCHA_API_KEY`。若要撤销博查平台上的密钥，应前往平台的「API KEY 管理」。

### 验证结果与脚本输出

`auth status --verify` 复用 `balance` 的鉴权和响应解析，默认只调用一次 `GET /v1/fund/remaining`。HTTP 200 且业务响应成功时表示该密钥可查询余额，零余额同样验证成功。此结果只覆盖该端点的鉴权。状态命令省略余额，查金额请用 `bocha balance`。[余额接口定义](https://docs.bocha.cn/api-reference/fund-remaining.md)

`auth status --output json` 输出三个字段。例如：

```json
{"source":"env","key_hint":"…7C92","verification":"not_checked"}
```

`source` 使用 `env`、`keyring` 或 `none`。缺少密钥时 `key_hint` 为 `null`。凭据库不可读时来源记为 `keyring`，尾号为 `null`，诊断说明读取失败。`verification` 和退出码如下。

| 情形 | `verification` | 退出码 |
| --- | --- | --- |
| 离线状态查询，已配置或确定未配置 | `not_checked` | 0 |
| 请求验证但缺少密钥，或本地密钥格式有误 | `not_checked` | 2 |
| 系统凭据库锁定或不可用，且需要读取保存项 | `not_checked` | 1 |
| 余额接口确认成功 | `verified` | 0 |
| 余额接口返回 HTTP 401 | `rejected` | 1 |
| 超时、403、限流、服务错误或响应异常 | `inconclusive` | 1 |

只要状态查询已执行，stdout 输出所选格式的状态，包括非零退出的验证结果，stderr 可附脱敏诊断。所有 `auth` 命令的输出、日志及报错均不包含完整密钥、认证请求头或上游原始响应体。

### 业务命令的输出安全

- 日志中不输出 `Authorization`、完整请求头或密钥。
- 网络错误、响应保存和重试信息写 stderr；结构化结果写 stdout。
- 保存原始响应时也要确保本地文件权限符合用户预期。

## 11. 功能验收清单

### 构建后的命令行验收用例

下表按默认零重试执行，服务端响应可使用本地测试服务固定。官方长 SSE 示例可直接作为回归输入。真实账号联调另见第 12 节。

| 调用及条件 | 可观察结果 | 请求次数 / 退出码 |
| --- | --- | --- |
| `bocha web search "退款" --rerank`，返回三条网页，其中第一条缺少可排序文本 | 重排输入只含后两条的标题及短描述。即使文字相同也能按索引回填。无文本网页在末尾，图片顺序不变 | 2 / 0 |
| 同上，额外传 `--summary --output json`，重排返回重复索引 | 搜索请求开启长摘要。重排输入优先使用长摘要。输出原搜索顺序和 `rerank.status=failed`，stderr 有诊断 | 2 / 0 |
| 同上，只返回一条可排序网页 | 原搜索顺序，`rerank.status=skipped` | 1 / 0 |
| `bocha ai search "杭州天气" --answer=false`，返回一条天气卡 | stdout 展示卡片内容。JSON 模式可取回完整来源消息 | 1 / 0 |
| `bocha ai search "杭州天气" --stream --output jsonl`，多条消息复用序号，最后收到 `done` | 所有消息各输出一行，次序与输入一致，最后一行为 `done` | 1 / 0 |
| 同上，末尾收到 `error` 或服务端提前关闭 | 已写事件仍可读。如果收到 `error` 则保留该事件，提前关闭时不合成 `done`。即使开启重试也只发送一次请求 | 1 / 1 |
| `bocha rerank --stdin --output json`，两条相同文本，`top_n=1`，服务端选中第二条 | 输出 `index=1` 和服务端分数。若索引越界，独立命令报错退出 1 | 1 / 0（有效索引） |
| `bocha jev decide --stdin --output json`，同一上下文含三种问题 | 一个请求体包含三个问题，结果可按原 ID 读取，保留真假概率和用量 | 1 / 0 |
| `bocha jev models --output json`，服务返回一个实际模型和两个别名 | 三项全部保留，不触发决策请求 | 1 / 0 |
| `bocha balance`，返回成功且金额为零 | 文本显示 `0.00 元`。选择 JSON 时保留 `success`、字符串 `code` 及毫秒时间戳 | 1 / 0 |
| `bocha web search "退款" --raw --rerank`，或 `bocha ai search "天气" --exclude example.com` | stderr 提示不支持的选项组合，stdout 为空 | 0 / 2 |
| `bocha rerank --stdin` 收到 51 条文档，或 `bocha jev decide` 缺少输入来源 | stderr 标明候选上限或输入要求 | 0 / 2 |
| `bocha web search "退款" --rerank --max-retries 1 --output json`，仅第二步首次返回 429 后成功 | 搜索一次、重排两次，输出 `rerank.status=applied` | 3 / 0 |
| `bocha ai search "天气" --stream --output-file result.txt`，流中断且目标已有内容 | stderr 报告中断，原目标内容完整，stdout 为空 | 1 / 1 |

### Web Search

- [ ] 所有 6 个请求参数均可使用。
- [ ] 文本、完整 JSON、输出文件可用。
- [ ] 网页、图片、摘要、空值、安全过滤标记不丢失。
- [ ] `dateLastCrawled` 不被错误转换为 UTC。
- [ ] `--rerank` 按分数重排网页并保留完整条目和图片。空结果、候选不足或重排失败时仍可使用原搜索结果，且可从 JSON 识别重排状态。

### Semantic Reranker

- [ ] 一级命令支持 JSON 文件与 stdin，校验候选数量和 `top_n`，正确保留原索引、相关性分数和可选原文。
- [ ] 默认搜索未开启重排时仅调用搜索接口。启用后复用独立命令的重排客户端。重排异常时按命令入口执行对应的退出和输出约定。

### AI Search

- [ ] 所有 6 个请求参数均可使用，不错误添加 `exclude`。
- [ ] `answer=false` 能只取参考源。
- [ ] 非流式消息与二次 JSON 解码可用。
- [ ] SSE 的 `message` / `done` / `error` 均可处理。
- [ ] 文本实时输出与 JSONL 原始事件均可用。
- [ ] 网页、图片、视频、抖音、24 种 V2 模态卡及未知类型均能保留。

### Jev

- [ ] Choice、Score、Noul 均可提交并正确显示。
- [ ] 多问题共享上下文、模型别名和模型列表可用。
- [ ] JSON 文件与 stdin 输入可用。
- [ ] 参数限制、请求 ID、`Retry-After` 和 `detail` 错误可处理。

### 账户与通用能力

- [ ] 全新环境执行 `auth status --output json` 得到 `source=none`、空尾号、`not_checked`，退出 0。加 `--verify` 后提示配置并以 2 退出，两次均无 HTTP 请求。
- [ ] 在 Windows、macOS 和具有 Secret Service 的 Linux 会话上，各用独立的临时凭据项测试保存、跨进程读取、替换、取消以及重复删除。空输入或凭据库写入失败不破坏原项。另用无 Secret Service 的 Linux 环境验证环境变量工作流。
- [ ] 环境变量和保存项配置为不同密钥时，状态只显示生效来源的尾号。清除该进程的环境变量后，状态切换为保存项。若环境变量密钥被拒绝，验证只发送该密钥，不再尝试保存项。
- [ ] 凭据库不可用时，已设置环境变量的业务命令可运行。未设置环境变量时，状态报告存储错误。用 `auth set` 保存失败后项目目录与用户配置目录均无密钥文件。
- [ ] 用模拟余额端点分别返回成功零余额、401、429 或超时。验证状态依次为 `verified`、`rejected`、`inconclusive`、`inconclusive`，状态输出没有金额。默认每例只请求一次。
- [ ] 用虚构密钥检查交互输入不回显，完整密钥不进入 stdout、stderr 或日志。用短密钥检查尾号也被完全遮盖。环境变量覆盖时执行 `auth unset`，仍能观察到环境变量生效。
- [ ] 余额查询可读且保留完整 JSON。
- [ ] API Key 不出现在命令示例、日志和错误输出中。
- [ ] 超时、有限重试、退出码、stdout / stderr 行为适合脚本调用。
- [ ] 官方 MCP 的两个搜索工具均可用 CLI 直接完成，并具有更完整的参数和数据输出。

## 12. 待官方确认或通过真实接口验证

1. Web Search 的实际分页参数与分页行为。
2. AI Search 是否接受单日和日期范围形式的 `freshness`。
3. AI Search 流式增量在复杂响应中的实际聚合边界；以真实事件验证 `index`、`seq_id` 和 `is_finish`。
4. 各字段的真实可空性，尤其是图片、模态卡和空结果。
5. 使用有权限的账号验证 `gte-rerank` 的真实成功响应、索引和错误结构。

这些项目不能在实现时自行发明协议，应保留为显式未知项。
