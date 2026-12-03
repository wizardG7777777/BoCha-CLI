---
title: "Skills"
description: "把博查联网搜索能力以 Skill 形式安装到您的智能体，让回答自带实时信息与来源链接。"
slug: "/tools/skills"
sidebarTitle: "Skills"
updated: "2026-10-11"
---

# Skills

博查提供开箱即用的 Agent 技能（Skill），让智能体具备实时联网搜索能力：它能调用博查 Web Search API 获取网页结果，为对话补充实时信息、核查事实、查询会变化的内容，并生成带来源链接的回答。

技能以 `SKILL.md` 文件形式分发，内置系统提示词、接口接入规范与标准工作流。把它加载到你的智能体后，智能体会在需要联网时自动调用博查搜索。

## 快速开始

### 步骤 1：获取 API Key

前往[博查AI开放平台](https://open.bocha.cn/api-keys)创建 API Key。技能通过 `BOCHA_API_KEY` 环境变量读取该密钥，请不要把真实密钥写入技能文件、提示词、前端代码或版本库。

### 步骤 2：获取并安装技能

在官方技能库 [Bocha-Labs/bocha-skills](https://github.com/Bocha-Labs/bocha-skills) 中找到需要的技能目录，将其中的 `SKILL.md` 复制到你的智能体指令或工具配置中；若你的客户端支持按链接加载技能，也可以直接把下面这句话发给它：

```bash
Read https://raw.githubusercontent.com/Bocha-Labs/bocha-skills/main/bocha-web-search/SKILL.md and follow the instructions to install the Bocha Web Search skill for my agent.
```

### 步骤 3：配置运行环境

在智能体的运行环境中注入 `BOCHA_API_KEY`。安装完成后向智能体提出一个需要联网的问题验证，例如“查一下今天杭州的天气，并给出来源链接”。

> **Warning**
>
> API Key 是账号级凭据，请通过服务端环境变量或密钥管理系统保存，避免在日志、错误消息和回答中输出。


## 可用技能

| 技能 | 名称 | 适用场景 |
| --- | --- | --- |
| [bocha-web-search](https://github.com/Bocha-Labs/bocha-skills/blob/main/bocha-web-search/SKILL.md) | `bocha-web-search` | 默认的联网搜索技能，适用于资料查询、事实核查和带来源引用的回答。 |
| [bocha-web-search-A2M](https://github.com/Bocha-Labs/bocha-skills/blob/main/bocha-web-search-A2M/SKILL.md) | `bocha-web-search-a2m` | 面向支付宝按量付费（A2M）场景，具体接入见[支付宝 A2A](/integrations/alipay)。 |

## 技能调用的接口参数

技能在后台调用 `POST https://api.bocha.cn/v1/web-search`。如需自定义技能，可参考以下参数：

| 参数 | 必填 | 说明 |
| --- | --- | --- |
| `query` | 是 | 搜索关键词。保留用户表达的时间范围，例如“最近”“今年”或具体日期。 |
| `freshness` | 否 | 时间范围。默认 `noLimit`；可使用 `oneDay`、`oneWeek`、`oneMonth`、`oneYear`、`YYYY-MM-DD` 或 `YYYY-MM-DD..YYYY-MM-DD`。 |
| `summary` | 否 | 是否返回网页文本摘要，默认 `false`。需要归纳内容或生成引用回答时建议设为 `true`。 |
| `include` | 否 | 限定检索网站。多个域名以 `\|` 或 `,` 分隔，最多 100 个。 |
| `exclude` | 否 | 排除检索网站。多个域名以 `\|` 或 `,` 分隔，最多 100 个。 |
| `count` | 否 | 返回数量，默认 `10`，取值范围 `1`–`50`。实际结果可能少于该值。 |

完整请求与响应字段以 [Web Search API 参考](/api-reference/web-search) 为准。

## 使用说明

- 技能只负责检索和整理结果，最终回答仍由智能体根据返回的可信来源生成。
- 从 `data.webPages.value` 读取网页结果，优先采用与问题直接相关、来源清晰、发布时间合适的条目。
- 搜索结果是回答的依据，不应把标题或摘要当作已验证事实；关键结论建议交叉核对多个来源，结果不足时明确说明不确定性。
- 生成带引用的回答时，按来源首次出现的顺序使用 `[1]`、`[2]` 编号，并在结尾的“参考资料”中列出标题、链接与站点名称。

## 常见问题

| 状态码 | 含义 | 处理建议 |
| --- | --- | --- |
| `400` | 请求参数错误 | 检查 `query` 是否为空，以及 `freshness`、`count` 的格式和范围。 |
| `401` | API Key 缺失或无效 | 检查运行环境中的 `BOCHA_API_KEY` 配置，不要在输出中回显密钥。 |
| `403` | 账户余额不足 | 前往[博查AI开放平台](https://open.bocha.cn)检查账户余额或配额。 |
| `429` | 请求过于频繁 | 降低调用频率，并在稍后重试。 |
| `500` | 搜索服务内部错误 | 可进行有限次数重试；持续失败时提示用户稍后再试。 |

接口响应中的 `log_id` 是请求追踪标识，排查问题时请记录该值。
