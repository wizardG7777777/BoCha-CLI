---
title: "Bocha Jev"
description: "Bocha Jev 结构化决策接口的接入信息、请求参数、响应格式与示例。"
slug: "/api/bocha-jev"
sidebarTitle: "Bocha Jev"
updated: "2026-09-28"
---

# Bocha Jev

Bocha Jev 是面向结构化决策的模型 API。输入任务上下文、决策指令和候选项，即可获得候选选择、等级评分或真假判断概率，适用于意图分类、业务路由、内容相关性评分等场景。一次请求可以包含多个问题，各问题共享同一份上下文，并独立返回结构化结果。接口不生成自然语言回答，不支持流式输出或会话历史。

在线调试：[Bocha Jev](/api-reference/bocha-jev)。

**一句话安装到你的 Agent**

```bash
Read https://jev.bocha.cn/install/skill.md and follow the instructions to install the Bocha Jev skill for my agent.
```

**Bocha Jev 演示：** [查看全部演示](https://jev.bocha.cn/)

- [一命通关 FC 超级玛丽](https://jev.bocha.cn/super-mario/)（32 关全部通关）
- [一命通关 FC 超级魂斗罗](https://jev.bocha.cn/super-contra/)
- [飞机大战](https://jev.bocha.cn/flight)
- [贪吃蛇](https://jev.bocha.cn/snake)
- [坦克大战](https://jev.bocha.cn/battle-city/)
- [俄罗斯方块](https://jev.bocha.cn/blocks)
- [限时跑酷](https://jev.bocha.cn/mario)

**模型更新（2026-09-26）**

模型的单问题输入上限已提升至 32K tokens，并增强了代码评价（正确性、效率、安全性、可维护性）、Agent 工具调用、意图分类、综合判断、事实核查和内容合规能力。

## 接入信息

| 项目         | 内容                                       |
| ------------ | ------------------------------------------ |
| 服务地址     | `https://jev.bocha.cn`                     |
| 决策接口     | `POST https://jev.bocha.cn/v1/systemone` |
| 默认模型     | `bocha-jev-v1`                             |
| 鉴权方式     | `Authorization: Bearer YOUR_API_KEY`       |
| 请求格式     | `application/json`，UTF-8 编码             |
| 响应格式     | JSON                                       |
| 默认调用频率 | 每用户 200 QPS，实际额度以账号配置为准     |

使用 Bocha 提供的 API Key 调用接口。建议在业务服务端读取环境变量中的密钥，不要将密钥写入前端页面或公开代码。

### 接口列表

| 方法 | 路径            | 用途                       | 是否需要鉴权 |
| ---- | --------------- | -------------------------- | ------------ |
| POST | `/v1/systemone` | 执行结构化决策             | 是           |
| GET  | `/v1/models`    | 查询可用模型               | 是           |

## 快速开始

以下请求判断一条客户消息是否表达了退款诉求；先把 `sk-xxxxxxxx` 替换为你的 API Key：

```bash
curl --request POST 'https://jev.bocha.cn/v1/systemone' \
  --header 'Authorization: Bearer sk-xxxxxxxx' \
  --header 'Content-Type: application/json' \
  --data-raw '{
    "model": "bocha-jev-v1",
    "state": "我的订单被重复扣款，请退还多收的费用。",
    "questions": {
      "refund": {
        "type": "noul",
        "instructions": "客户是否要求退款？"
      }
    }
  }'
```

读取响应中的 `answers.refund.noul`，即可得到判断为真的概率。这个值是 0–1 之间的数字，不是布尔值；业务方可自行设定阈值。

例如，`noul` 为 `0.98` 时，表示模型给出的“客户要求退款”的概率为 0.98，不表示结果一定正确。

## 执行结构化决策

### 请求地址

```http
POST https://jev.bocha.cn/v1/systemone
Authorization: Bearer YOUR_API_KEY
Content-Type: application/json
```

### 请求参数

**顶层字段**

| 字段        | 类型                    | 必填 | 说明                                                         |
| ----------- | ----------------------- | ---- | ------------------------------------------------------------ |
| `model`     | String                  | 否   | 默认 `bocha-jev-v1`；也接受 `bocha-jev-latest`、`jev-latest`。省略时使用默认模型，不接受 `null`。 |
| `state`     | String / Object / Array | 是   | 所有问题共享的上下文。根节点不能是数字、布尔值或 `null`；对象和数组内部可以包含合法 JSON 值。 |
| `questions` | Object                  | 是   | 问题 ID 到问题定义的映射，包含 1–32 个问题。问题 ID 由调用方自定义，响应沿用相同 ID。 |

**问题字段**

| 字段           | 类型                           | 必填       | 说明                                                         |
| -------------- | ------------------------------ | ---------- | ------------------------------------------------------------ |
| `type`         | String                         | 是         | 问题类型：`choice`、`score` 或 `noul`，区分大小写。          |
| `instructions` | String / Object / Array / null | 否         | 决策指令。字符串最多 8192 个字符；对象、数组按 JSON 序列化后参与模型输入。可省略或传 `null`，建议填写明确指令。 |
| `criteria`     | Object / Array / null          | 视类型而定 | 候选项、评分等级或真假描述。不同问题类型的规则见下文。       |

### Choice：候选选择

从多个候选项中选择一项。

`criteria` 必填，必须是包含 **2–255 项**的对象。键是候选 ID，值是候选内容，可使用任意合法 JSON 值，推荐使用清晰的文字描述。

```json
{
  "type": "choice",
  "instructions": "选择负责处理这条消息的团队。",
  "criteria": {
    "billing": "账单、付款、退款",
    "technical": "技术故障",
    "sales": "采购咨询"
  }
}
```

对应答案包含：

| 字段            | 类型   | 说明                                               |
| --------------- | ------ | -------------------------------------------------- |
| `type`          | String | 固定为 `choice`。                                  |
| `choice`        | String | 选中的候选 ID，例如 `billing`。                    |
| `probabilities` | Object | 候选 ID 到概率的映射，各值范围为 0–1，合计约为 1。 |
| `confidence`    | Number | 最高候选概率。                                     |

### Score：等级评分

根据有序等级给出评分。

`criteria` 必填，必须是包含 **1–10 项**的数组。每项可以是字符串、对象或数组；建议至少提供两个等级，并按低到高排列。

```json
{
  "type": "score",
  "instructions": "这条消息与退款处理的相关程度？",
  "criteria": [
    "无关",
    "间接相关",
    "直接相关"
  ]
}
```

对应答案包含：

| 字段            | 类型   | 说明                                                         |
| --------------- | ------ | ------------------------------------------------------------ |
| `type`          | String | 固定为 `score`。                                             |
| `score`         | Number | 等级索引的概率加权平均，可以是小数。                         |
| `probabilities` | Object | 等级索引到概率的映射，HTTP JSON 中的键为 `"0"`、`"1"` 等字符串。 |
| `legend`        | Object | 等级索引到原始等级描述的映射。                               |
| `confidence`    | Number | 最高等级概率。                                               |

等级索引从 **0** 开始，计算方式为：

```plain
score = Σ（等级索引 × 对应概率）
```

如果共有 3 个等级，评分范围为 0–2。等级描述中写入的数字不改变索引计分方式。例如，`["1分", "3分", "5分"]` 的计分索引仍然是 0、1、2。

### Noul：真假判断

判断某个条件是否成立，返回判断为真的概率。

`criteria` 可以省略或传 `null`。自定义时必须是对象，仅接受 `false`、`true` 两个键，也可以只提供其中一个。值可以是字符串、对象、数组或 `null`；缺失或为 `null` 的一侧使用默认描述 `False` / `True`。

```json
{
  "type": "noul",
  "instructions": "客户是否要求退款？",
  "criteria": {
    "false": "未要求退款",
    "true": "要求退款"
  }
}
```

对应答案包含：

| 字段   | 类型   | 说明                         |
| ------ | ------ | ---------------------------- |
| `type` | String | 固定为 `noul`。              |
| `noul` | Number | 判断为真的概率，范围为 0–1。 |

判断为假的概率为 `1 - noul`。此类型不额外返回 `confidence` 或 `probabilities`。如果业务需要布尔值，应结合业务验证自行设定阈值。

### 输入限制

以下限制适用于当前 `bocha-jev-v1` 模型：

| 限制项             | 上限或规则                                                 |
| ------------------ | ---------------------------------------------------------- |
| 每请求问题数       | 1–32 个。                                                  |
| Choice 候选数      | 每个问题 2–255 项。                                        |
| Score 等级数       | 每个问题 1–10 项。                                         |
| 每请求候选总数     | 最多 1024 项；累加全部问题，每个 Noul 按 2 个候选计算。    |
| 请求体大小         | 原始请求体最多 256 KiB，即 262144 字节。                   |
| 规范化后的请求大小 | 最多 256 KiB；模型映射、序列化后的请求同样受此限制。       |
| 每问题输入长度     | 最多 32K tokens（32,768 tokens），包含 JSON 提示模板、共享 `state`、该问题的 `instructions` 和全部候选内容。 |
| 字符串指令长度     | 最多 8192 个字符，同时受每问题输入 token 上限约束。      |
| 未定义字段         | 不接受额外的请求或问题字段，例如 `stream`、`temperature`。 |

例如，一个 Choice 问题有 10 个候选，这些候选与共享上下文、指令共同占用该问题的 32K tokens 配额。多个问题分别计限，因此整次请求累计的 `input_tokens` 可以超过 32,768，但仍受请求体大小限制。超出单问题输入上限时返回 `422`；字符数不等于 token 数。

### 成功响应

成功时返回 HTTP `200`，JSON 顶层字段如下，不增加 `code`、`msg` 或 `data` 包装。

| 字段       | 类型   | 说明                                                   |
| ---------- | ------ | ------------------------------------------------------ |
| `model`    | String | 实际使用的模型 ID；使用别名请求时，仍返回实际模型 ID。 |
| `answers`  | Object | 问题 ID 到答案的映射，答案结构取决于问题类型。         |
| `usage`    | Object | 输入、输出 token 用量。                                |
| `metadata` | Object | 模型推理耗时、模型状态等扩展信息。                     |

**Usage**

| 字段            | 类型    | 说明                                                         |
| --------------- | ------- | ------------------------------------------------------------ |
| `input_tokens`  | Integer | 所有候选展开后的输入 token 累计值，不含补齐 token。共享上下文会按候选重复计数。 |
| `output_tokens` | Integer | 当前模型固定为 0，因为接口进行决策评分，不生成文本。         |

`usage` 不返回独立的 `total_tokens` 字段。如需总量，可计算 `input_tokens + output_tokens`。当前 token 用量用于调用统计，服务不执行扣费；后续计费政策以平台公布的信息为准。

**Metadata**

| 字段                    | 类型    | 说明                                                         |
| ----------------------- | ------- | ------------------------------------------------------------ |
| `inference_ms`          | Number  | 模型前向推理耗时，单位毫秒；多批次时累计，不等于端到端响应耗时。 |
| `cuda_graph_enabled`    | Boolean | 后端是否启用 CUDA Graph 加速，不代表每次请求均命中加速路径。 |
| `checkpoint_status`     | String  | 模型状态，当前为 `experimental`。                            |
| `calibrated`            | Boolean | 是否已进行温度校准，不表示所有业务场景的概率均准确。         |
| `confidence_definition` | String  | 当前为 `maximum candidate probability; not guaranteed correctness`。 |

Choice 和 Score 的 `confidence` 表示最高候选概率，不等于结果正确率。应结合真实业务样本验证模型效果和判定阈值。

## 完整请求与响应示例

一次请求同时完成团队选择、退款判断和相关性评分。

### 请求

将以下内容保存为 `request.json`：

```json
{
  "model": "bocha-jev-v1",
  "state": "我的订单被重复扣款，请退还多收的费用。",
  "questions": {
    "department": {
      "type": "choice",
      "instructions": "选择负责团队。",
      "criteria": {
        "billing": "账单、付款、退款",
        "technical": "技术故障",
        "sales": "采购咨询"
      }
    },
    "refund": {
      "type": "noul",
      "instructions": "客户是否要求退款？"
    },
    "relevance": {
      "type": "score",
      "instructions": "这条消息与退款处理的相关程度？",
      "criteria": ["无关", "间接相关", "直接相关"]
    }
  }
}
```

发送请求：

```bash
curl --request POST 'https://jev.bocha.cn/v1/systemone' \
  --header 'Authorization: Bearer sk-xxxxxxxx' \
  --header 'Content-Type: application/json' \
  --data-binary @request.json
```

### 响应

以下为结构示例，概率、token 数和耗时仅用于说明，实际结果会随输入和运行状态变化。

```json
{
  "model": "bocha-jev-v1",
  "answers": {
    "department": {
      "type": "choice",
      "choice": "billing",
      "probabilities": {
        "billing": 0.88,
        "technical": 0.04,
        "sales": 0.08
      },
      "confidence": 0.88
    },
    "refund": {
      "type": "noul",
      "noul": 0.98
    },
    "relevance": {
      "type": "score",
      "score": 1.93,
      "probabilities": {
        "0": 0.02,
        "1": 0.03,
        "2": 0.95
      },
      "confidence": 0.95,
      "legend": {
        "0": "无关",
        "1": "间接相关",
        "2": "直接相关"
      }
    }
  },
  "usage": {
    "input_tokens": 348,
    "output_tokens": 0
  },
  "metadata": {
    "inference_ms": 185.36,
    "cuda_graph_enabled": true,
    "checkpoint_status": "experimental",
    "calibrated": true,
    "confidence_definition": "maximum candidate probability; not guaranteed correctness"
  }
}
```

## 查询模型

### 请求示例

```bash
curl 'https://jev.bocha.cn/v1/models' \
  --header 'Authorization: Bearer sk-xxxxxxxx'
```

### 响应示例

```json
{
  "models": [
    {
      "name": "bocha-jev-v1",
      "description": "Bocha Jev structured decision model",
      "release_date": "2026-09-22"
    },
    {
      "name": "bocha-jev-latest",
      "description": "Compatibility alias for bocha-jev-v1",
      "release_date": "2026-09-22"
    },
    {
      "name": "jev-latest",
      "description": "Compatibility alias for bocha-jev-v1",
      "release_date": "2026-09-22"
    }
  ]
}
```

| 字段     | 说明                                               |
| -------- | -------------------------------------------------- |
| `models` | SDK 使用的模型列表，每项包含名称、描述和发布日期。 |

当前支持 `bocha-jev-v1`、`bocha-jev-latest`、`jev-latest` 三个模型名。后两个是兼容别名，当前均指向 Bocha 自有模型 `bocha-jev-v1`。实际可用模型以此接口返回为准。

## 限流与错误处理

### 调用频率

默认每用户 **200 QPS**，按每个自然秒计数，下一秒重新计算。具体额度以账号配置为准。

- 同一用户的多个 API Key 共享额度，不按每个 Key 单独分配。
- `/v1/systemone` 与 `/v1/models` 合并计数。
- 鉴权通过后，一个 HTTP 请求计一次调用，不按其中的问题或候选数量计次；参数错误或限流拒绝的请求也计入当秒计数。
- 达到限额后返回 `429`，本服务的 QPS 拒绝响应携带 `Retry-After: 1`。
- 上游也可能返回限流或繁忙错误，请以实际响应的 `Retry-After` 为准。

对 `429`、`503`、`529` 可进行有次数上限的退避重试，优先遵循 `Retry-After`，避免立即重复发送大量请求。对鉴权或参数错误，应先修正请求。

### HTTP 状态码

接口使用 HTTP 状态码表示结果，不额外返回业务 `code`。错误响应统一采用 JSON；常规 `detail` 为字符串或参数校验错误数组。

| HTTP 状态码 | 含义                                                         | 建议处理方式                                        |
| ----------- | ------------------------------------------------------------ | --------------------------------------------------- |
| `200`       | 请求成功                                                     | 读取响应 JSON。                                     |
| `400`       | 请求格式错误，例如非法 URL                                   | 检查 HTTP 请求格式。                                |
| `401`       | API Key 缺失或无效                                           | 检查 Bearer 格式和密钥。                            |
| `404`       | 接口路径不存在                                               | 检查路径；根路径 `/` 不是业务接口。                 |
| `405`       | 请求方法不支持                                               | 决策接口使用 POST，模型列表使用 GET。               |
| `406`       | 无法提供请求指定的响应类型                                   | 检查 `Accept` 请求头，建议使用 `application/json`。 |
| `413`       | 原始请求体超过 256 KiB                                       | 减少上下文或候选内容。                              |
| `415`       | 请求 Content-Type 不支持                                     | 决策接口设置 `Content-Type: application/json`。     |
| `422`       | JSON、模型名、字段、问题数、候选数、规范化大小或 token 长度不符合要求 | 根据 `detail` 修正输入。                            |
| `429`       | 调用频率超过限额                                             | 按 `Retry-After` 等待后重试。                       |
| `500`       | 服务内部错误                                                 | 保留请求 ID，联系技术支持。                         |
| `502`       | 上游网关错误                                                 | 稍后重试，持续失败时联系技术支持。                  |
| `503`       | 服务暂时不可用                                               | 如有 `Retry-After`，按其等待后重试。                |
| `529`       | 模型繁忙                                                     | 按 `Retry-After` 等待后重试。                       |

其他上游 HTTP 错误码也可能被保留。上游 HTML 或纯文本错误会转换成 JSON 错误体，不向调用方返回 HTML 错误页面。

### 错误示例

**鉴权失败，HTTP 401：**

```json
{
  "detail": "invalid API key"
}
```

**模型不存在，HTTP 422：**

```json
{
  "detail": "unknown model: unknown-model"
}
```

**参数校验失败，HTTP 422：**

```json
{
  "detail": [
    {
      "type": "too_short",
      "loc": ["body", "questions"],
      "msg": "Dictionary should have at least 1 item after validation, not 0",
      "input": {},
      "ctx": {
        "field_type": "Dictionary",
        "min_length": 1,
        "actual_length": 0
      }
    }
  ]
}
```

**问题输入过长，HTTP 422：**

```json
{
  "detail": "input exceeds checkpoint token limit"
}
```

**用户 QPS 超限，HTTP 429，响应头包含 `Retry-After: 1`：**

```json
{
  "detail": "user QPS limit exceeded"
}
```

**服务暂不可用，HTTP 503：**

```json
{
  "detail": "upstream service unavailable"
}
```

**上游非 JSON 错误转换后的响应体，状态码保留上游原值：**

```json
{
  "detail": "upstream service error"
}
```

### 请求追踪

`/v1/systemone` 和 `/v1/models` 的响应通常带有以下请求追踪头：

| 响应头               | 说明                                                      |
| -------------------- | --------------------------------------------------------- |
| `X-Bocha-Request-Id` | Bocha 为本次 HTTP 调用生成的请求 ID，可用于查询调用记录。 |
| `X-Request-Id`       | 上游提供时透传，可能不存在。                              |
| `Retry-After`        | 限流或暂时不可用时的重试等待提示，可能不存在。            |

遇到问题时，请保留请求 ID、HTTP 状态码、调用时间和错误响应。调用记录时间按北京时间（UTC+8）统计。

## Python 调用示例

### 使用 HTTP 客户端

安装依赖：

```bash
pip install requests
```

运行以下 Python 示例：

```python
import requests

BOCHA_JEV_API_KEY = "sk-xxxxxxxx"  # 替换为你的 API Key

payload = {
    "model": "bocha-jev-v1",
    "state": {"message": "我的订单被重复扣款，请退款。"},
    "questions": {
        "department": {
            "type": "choice",
            "instructions": "选择负责团队。",
            "criteria": {
                "billing": "付款退款",
                "technical": "技术故障",
            },
        },
        "relevance": {
            "type": "score",
            "instructions": "与退款相关的程度。",
            "criteria": ["无关", "相关"],
        },
        "refund": {
            "type": "noul",
            "instructions": "是否要求退款？",
        },
    },
}

response = requests.post(
    "https://jev.bocha.cn/v1/systemone",
    headers={"Authorization": f"Bearer {BOCHA_JEV_API_KEY}"},
    json=payload,
    timeout=(5, 30),
)
request_id = response.headers.get("X-Bocha-Request-Id")
if not response.ok:
    raise RuntimeError(
        f"HTTP {response.status_code}, request_id={request_id}, "
        f"retry_after={response.headers.get('Retry-After')}, body={response.text}"
    )

result = response.json()
print("请求 ID：", request_id)
print("负责团队：", result["answers"]["department"]["choice"])
print("相关性评分：", result["answers"]["relevance"]["score"])
print("退款概率：", result["answers"]["refund"]["noul"])
print("输入 token 数：", result["usage"]["input_tokens"])
```

生产环境请改用服务端环境变量或密钥管理系统保存 API Key，不要把密钥硬编码在代码或版本库中。

### 使用 Jev / TypeSafe Python SDK

以下示例采用参考文档中的兼容版本 `typesafe-sdk==0.7.1`：

```bash
pip install typesafe-sdk==0.7.1
```

运行以下 Python 示例：

```python
from typesafe_sdk import TypeSafeClient, Choice, Score, Noul

BOCHA_JEV_API_KEY = "sk-xxxxxxxx"  # 替换为你的 API Key

with TypeSafeClient(
    api_key=BOCHA_JEV_API_KEY,
    base_url="https://jev.bocha.cn",
    model="bocha-jev-v1",
) as client:
    result = client.system_one(
        state={"message": "重复扣款，请退款。"},
        questions={
            "department": Choice(
                instructions={"task": "选择负责团队"},
                criteria={"billing": "付款退款", "technical": "技术故障"},
            ),
            "relevance": Score(
                instructions="与退款相关程度",
                criteria=["无关", "相关"],
            ),
            "refund": Noul(instructions="是否要求退款"),
        },
    )
    print(result.choices["department"].choice)
    print(result.scores["relevance"].score)
    print(result.nouls["refund"].noul)
    print(client.models.list().models)
```

异步调用可使用 `AsyncTypeSafeClient`，并通过 `await client.system_one(...)` 获取结果。Python SDK 的 Score 概率和 legend 映射使用整数索引，原始 HTTP JSON 使用字符串索引。

## JavaScript 调用示例

以下示例采用参考文档中的兼容版本 `@typesafe-ai/sdk@0.6.0`，运行环境为 Node.js 20+。

```bash
npm install @typesafe-ai/sdk@0.6.0
```

将以下代码保存为 `example.mjs`，执行 `node example.mjs`：

```javascript
import { TypeSafeClient, choice, score, noul } from "@typesafe-ai/sdk";

const client = new TypeSafeClient({
  apiKey: "sk-xxxxxxxx", // 替换为你的 API Key
  baseURL: "https://jev.bocha.cn",
  defaultModel: "bocha-jev-v1",
});

const result = await client.systemOne({
  state: { message: "重复扣款，请退款。" },
  questions: {
    department: choice(
      { task: "选择负责团队" },
      { billing: "付款退款", technical: "技术故障" },
    ),
    relevance: score("与退款相关程度", ["无关", "相关"]),
    refund: noul("是否要求退款"),
  },
});

console.log(result.answers.department.choice);
console.log(result.answers.relevance.score);
console.log(result.answers.refund.noul);
console.log(await client.models.list());
```

生产环境请改用服务端环境变量或密钥管理系统保存 API Key，不要把密钥硬编码在代码或版本库中。

SDK 的服务地址填写 `https://jev.bocha.cn`，不追加 `/v1` 或 `/v1/systemone`。SDK 默认的 `jev-latest` 在 Bocha Jev 中是 `bocha-jev-v1` 的兼容别名。协议兼容不表示不同服务的模型效果、置信度含义或 token 计量完全相同，应以本文的字段说明和当前模型能力为准。
