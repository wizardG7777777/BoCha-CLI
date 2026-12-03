---
title: "MCP"
description: "通过MCP插件的形式，将博查搜索接入支持工具调用的Agent客户端。"
slug: "/tools/mcp"
sidebarTitle: "MCP"
updated: "2026-09-28"
---

# MCP

## 快速开始

### 使用 Streamable HTTP 服务器（Streamable HTTP）

**快速调试（可选步骤）**

```Bash
npx @modelcontextprotocol/inspector
```

![使用 MCP Inspector 调试 Streamable HTTP 服务](/images/tools/mcp/4.png)

**客户端配置方式**

- Endpoint：https://mcp.bochaai.com/mcp
- 鉴权方式：Headers，`"Authorization": "Bearer sk-****"`

```JSON
{
  "mcpServers": {
    "bocha-mcp": {
      "url": "https://mcp.bochaai.com/mcp",
      "headers": {
        "Authorization": "Bearer sk-****"
      }
    }
  }
}
```

### 在阿里云百炼中使用

**详细教程**

https://bailian.console.aliyun.com/cn-beijing/store/mcp/detail/market-cmapi00069848

![在阿里云百炼中使用博查 MCP](/images/tools/mcp/5.png)

## 工具说明

### Bocha Search MCP Server

Bocha is a Chinese search engine for AI, This server provides tools for searching the web using Bocha Search API.

It allows you to get enhanced search details from billions of web documents, including weather, news, wikis, healthcare, train tickets, images, and more.

### Available Tools

**bocha_web_search**

Search with Bocha Web Search and get enhanced search details from billions of web documents, including page titles, urls, summaries, site names, site icons, publication dates, image links, and more.

Args:

- query: Search query (required)
- freshness: The time range for the search results. (Available options YYYY-MM-DD, YYYY-MM-DD..YYYY-MM-DD, noLimit, oneYear, oneMonth, oneWeek, oneDay. Default is noLimit)
- count: Number of results (1-50, default 10)

**bocha_ai_search**

Search with Bocha AI Search, recognizes the semantics of search terms and additionally returns structured modal cards with content from vertical domains.

Args:

- query: Search query (required)
- freshness: The time range for the search results. (Available options noLimit, oneYear, oneMonth, oneWeek, oneDay. Default is noLimit)
- count: Number of results (1-50, default 10)

### Output Format

All search results will be formatted as text with clear sections for each

result item, including:

- Bocha Web search: Title, URL, Description, Published date and Site name
- Bocha AI search: Title, URL, Description, Published date, Site name, and structured data card
