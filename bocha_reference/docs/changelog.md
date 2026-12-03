---
title: "产品更新"
description: "博查搜索功能迭代与规范更新记录（按时间倒序排列）。"
slug: "/changelog"
updated: "2026-09-24"
---

# 产品更新

## 时间：2025-04-24

### Web Search API、AI Search API 支持指定搜索网站范围

支持指定搜索 site 范围，有两种用法：

1. 推荐使用 `include` 参数，多个域名使用 `|` 或 `,` 分隔，最多不能超过 20 个。
2. 在 `query` 参数中使用 `site:`，例如：`site:xxx.com 天空为什么是蓝色的`。

详见 [Web Search API](/api/web-search)。

---

## 时间：2025-04-14

### Bocha Search MCP Server 发布

**使用本地部署包**

代码仓库：[Bocha Search MCP Server](https://github.com/BochaAI/bocha-search-mcp)。

```json
{
  "mcpServers": {
    "bocha-search-mcp": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/to/bocha-search-mcp",
        "run",
        "bocha-search-mcp"
      ],
      "env": {
        "BOCHA_API_KEY": "YOUR_API_KEY"
      }
    }
  }
}
```

**使用 SSE 服务器**

服务地址：`https://mcp.bocha.cn/sse`。

```json
{
  "mcpServers": {
    "bocha-mcp": {
      "url": "https://mcp.bocha.cn/sse",
      "headers": {
        "Authorization": "Bearer YOUR_API_KEY"
      }
    }
  }
}
```

**在阿里云百炼中使用**

前往 [阿里云百炼 MCP 广场](https://bailian.console.aliyun.com/?tab=mcp#/mcp-market/detail/bochaai_search) 接入。

---

## 时间：2025-04-06

### Web Search API 支持搜索日期范围和指定日期

`freshness` 参数支持搜索日期范围或指定日期，此时不会被 `query` 改写覆盖。

- 日期范围：`YYYY-MM-DD..YYYY-MM-DD`，例如 `2025-01-01..2025-04-06`。
- 指定日期：`YYYY-MM-DD`，例如 `2025-04-06`。

**搜索日期范围**

```bash
curl --location 'https://api.bocha.cn/v1/web-search' \
  --header 'Authorization: Bearer YOUR_API_KEY' \
  --header 'Content-Type: application/json' \
  --data '{
    "query": "阿里巴巴2024年的ESG报告",
    "summary": true,
    "freshness": "2024-01-01..2024-12-31",
    "count": 50
  }'
```

**搜索指定日期**

```bash
curl --location 'https://api.bocha.cn/v1/web-search' \
  --header 'Authorization: Bearer YOUR_API_KEY' \
  --header 'Content-Type: application/json' \
  --data '{
    "query": "杭州今天天气",
    "summary": true,
    "freshness": "2025-04-06",
    "count": 50
  }'
```

---

## 时间：2025-03-02

### Web Search API 单次搜索最多返回 50 条结果

支持 `count=50`，单次搜索最多返回 50 条。

```bash
curl --location 'https://api.bocha.cn/v1/web-search' \
  --header 'Authorization: Bearer YOUR_API_KEY' \
  --header 'Content-Type: application/json' \
  --data '{
    "query": "阿里巴巴2024年的ESG报告",
    "summary": true,
    "freshness": "noLimit",
    "count": 50
  }'
```

---

## 时间：2025-02-18

### 新增余额查询接口

可以通过 [余额查询 API](/api/fund-remaining) 实时查询账户的余额情况。

```bash
curl --request GET 'https://api.bocha.cn/v1/fund/remaining' \
  --header 'Authorization: Bearer YOUR_API_KEY' \
  --header 'Content-Type: application/json'
```

---

## 时间：2025-02-13

### Ollama + DeepSeek R1 + 联网本地部署教程更新

感谢刘博洋先生的支持，教程新增使用 pip 安装和 Docker 快速安装的方法，并加入通过函数调用使用博查搜索的方式。

该方式无需下载 DeepSeek 模型，可通过 API 调用 DeepSeek 模型。详见 [在 Ollama + OpenWebUI 中使用博查联网搜索能力](https://aq6ky2b8nql.feishu.cn/wiki/YGp9wMuEKiYYIjkeo0ncIETRnBg)。

---

## 时间：2025-02-04

### AI Search API 单次搜索最多返回 50 条结果

一次搜索返回结果增加至最多 50 条，默认 10 条，通过 `count` 参数设置返回数量。

```python
import requests
import json

url = "https://api.bocha.cn/v1/ai-search"
payload = json.dumps({
    "query": "阿里巴巴2024年的ESG报告",
    "freshness": "noLimit",
    "count": 50,
    "answer": False,
    "stream": False
})
headers = {
    "Authorization": "Bearer YOUR_API_KEY",
    "Content-Type": "application/json"
}

response = requests.request("POST", url, headers=headers, data=payload)
print(response.text)
```

---

## 时间：2025-01-03

### AI Search API 升级

1. 新增 12 种内容源的模态卡：天气、百科、医疗、万年历、火车、星座属相、贵金属、汇率、油价、手机参数（对比）、股票、汽车。
2. 网页搜索结果增加至最多 25 条。
3. 搜索结果支持关闭大模型总结。
4. 搜索接口性能提升，最快 500ms 响应。

请求示例：

```bash
curl --location 'https://api.bocha.cn/v1/ai-search' \
  --header 'Authorization: Bearer YOUR_API_KEY' \
  --header 'Content-Type: application/json' \
  --data '{
    "query": "北京天气",
    "answer": false,
    "stream": false
  }'
```

---

## 时间：2024-12-13

### Web Search API 升级

- 支持显示网站名称 `siteName`。
- 支持显示网站图标 `siteIcon`。
- 搜索结果数量 `count` 最大值由 8 个增加至 10 个。

---

## 时间：2024-09-17

### Agent Search API 正式发布

首发 13 个智能体，覆盖新闻、视频、生活、知识、商业、行业等类别，包括：

- 新闻类：头条新闻。
- 视频类：抖音（竖版视频）、西瓜（横版视频）。
- 生活类：机票、火车票、景点、酒店、餐厅。
- 知识类：百科、文库、学术。
- 商业类：企业搜索。

全部支持自然语言搜索（`searchType=neural`）。

---

## 时间：2024-08-20

### 网页摘要的文本长度提升 10～100 倍

一句话描述：大幅增加网页摘要的文本长度，**提升10～100倍**。

本次更新的重点功能有：

- 支持指定搜索网页的时间范围，最快可搜索 **一天内** 的新网页
- 支持显示长文本摘要
- 提升snippet文本长度，最长 **500** 字
- 提升API用量限制阈值

### 支持指定搜索网页的时间范围

在对搜索结果时效性要求比较高的场景中，可以通过指定搜索网页的时间范围，获得更新的搜索内容。

- 请求参数：freshness（可选），参数值：oneDay（一天内）、oneWeek（一周内）、oneMonth（一个月内）、oneYear（一年内）、noLimit（无限制，默认）
- 支持API：web search api、ai search api
- 搜索示例：黑神话悟空无伤通关，时间范围：一天内

![指定搜索网页时间范围的配置示例](/images/about/changelog/6.png)

### 支持显示总结摘要（内测功能）

在搜索结果中，给出和搜索问题语义最相关的总结摘要文字，把最准确的内容提供给AI使用。

- 请求参数：summary（可选），参数值：true、false（默认）
- 支持API：web search api
- 搜索示例：2024年阿里巴巴的esg报告，显示摘要

![显示总结摘要的搜索结果示例](/images/about/changelog/7.png)

### snippet 文本长度提升 10 倍

传统搜索引擎对网页整体简介的文本大多在50字左右，我们将 snippet 提升至最长500字，更适合AI使用。

- 请求参数：无需新增参数
- 支持API：web search api、ai search api
- 搜索示例：2024年阿里巴巴的esg报告

![博查搜索返回长文本摘要的示例](/images/about/changelog/8.png)

- 传统搜索引擎对比：2024年阿里巴巴的esg报告，简介仅50多个字。

![传统搜索引擎短摘要的对比示例](/images/about/changelog/9.png)

### 提升 API 用量限制阈值

我们近期对整体系统进行了扩容，已经支持更多用户的API调用频率，因此提升了API用量限制阈值。

新：

| **档位** | **累计充值金额** | **并发数（QPS）** | **分钟请求数（QPM）** | **每天请求数（QPD）** |
| -------- | ---------------- | ----------------- | --------------------- | --------------------- |
| Free     | ￥0              | 1                 | 3                     | 30                    |
| Tiger 1  | ￥50             | 5                 | 200                   | 1000                  |
| Tiger 2  | ￥100            | 10                | 500                   | 2000                  |
| Tiger 3  | ￥500            | 50                | 2000                  | 5000                  |
| Tiger 4  | ￥5000           | 100               | 5000                  | 100000                |
| Tiger 5  | ￥20000          | 150               | 不限                  | 不限                  |

旧：

| **档位** | **累计充值金额** | **并发数（QPS）** | **分钟请求数（QPM）** | **每天请求数（QPD）** |
| -------- | ---------------- | ----------------- | --------------------- | --------------------- |
| Free     | ￥0              | 1                 | 3                     | 30                    |
| Tiger 1  | ￥50             | 5                 | 50                    | 500                   |
| Tiger 2  | ￥100            | 10                | 100                   | 1000                  |
| Tiger 3  | ￥500            | 50                | 500                   | 5000                  |
| Tiger 4  | ￥5000           | 100               | 5000                  | 50000                 |
| Tiger 5  | ￥20000          | 150               | 不限                  | 不限                  |

---

<section className="bocha-faq-contact" aria-labelledby="bocha-changelog-contact-title">
  <p className="bocha-faq-contact-intro">欢迎加入博查交流群，体验最新功能。</p>
  <div className="bocha-faq-contact-card">
    <h2 id="bocha-changelog-contact-title">更多联系方式</h2>

    <div className="bocha-faq-qr-grid bocha-faq-qr-grid-four">
      <div className="bocha-faq-qr"><img src="/images/faq/bocha-official-qr.png" alt="博查官网二维码" /><span>博查官网</span></div>
      <div className="bocha-faq-qr"><img src="/images/faq/wechat-official-qr.png" alt="微信公众号二维码" /><span>微信公众号</span></div>
      <div className="bocha-faq-qr"><img src="/images/faq/technical-support-qr.png" alt="技术支持二维码" /><span>技术支持</span></div>
      <div className="bocha-faq-qr"><img src="/images/faq/business-cooperation-qr.png" alt="商务合作二维码" /><span>商务合作</span></div>
    </div>

    <div className="bocha-faq-contact-links">
      <p><strong>博查搜索：</strong><a href="https://bocha.cn">https://bocha.cn</a></p>
      <p><strong>技术支持邮箱：</strong><a href="mailto:support@bochaai.com">support@bochaai.com</a></p>
      <p><strong>博查AI开放平台：</strong><a href="https://open.bocha.cn">https://open.bocha.cn</a></p>
      <p><strong>商务合作邮箱：</strong><a href="mailto:market@bochaai.com">market@bochaai.com</a></p>
    </div>
  </div>
</section>
