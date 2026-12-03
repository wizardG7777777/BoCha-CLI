---
title: "n8n"
description: "可通过MCP的形式，将博查搜索接入 n8n 平台。"
slug: "/integrations/n8n"
sidebarTitle: "n8n"
updated: "2026-09-28"
---

# n8n

n8n 是一个兼具可视化画布与代码能力的工作流自动化平台：支持拖拽节点搭建流程，也可以按需使用 JavaScript 或 Python 处理数据，并逐步查看运行结果；同时支持自托管，让工作流运行在自己的服务器上。

想让 AI 助手在回答问题时先搜索最新信息，可以用 n8n 把博查搜索 MCP 接入应用。具体步骤如下。

## 添加博查 MCP

### 1. 启用 Chat

进入 n8n 后，点击左下角 **Settings**（设置），启用 **Chat**。

![在 n8n 设置中启用 Chat](/images/integrations/n8n/img.png)

### 2. 配置模型

在左侧功能区选择 **New Chat**。点击对话框上方的模型配置入口，选择要使用的模型。

![在 New Chat 中打开模型配置](/images/integrations/n8n/img_1.png)

![选择对话使用的模型](/images/integrations/n8n/img_2.png)

### 3. 添加模型密钥

将调用模型所需的 API Key 填入窗口，点击 **Save**（保存）。页面提示创建成功后，模型凭证即配置完成。

![填写模型 API Key](/images/integrations/n8n/img_3.png)

![确认模型凭证创建成功](/images/integrations/n8n/img_4.png)

### 4. 添加 MCP 工具

点击对话框左下角的 **Tools**（工具）→ **MCP Client Tool**。在弹出的配置窗口中，将 Endpoint 填为 `https://mcp.bochaai.com/mcp`；选择 **Bearer Auth Account**，在 **Bearer token** 中填写自己的博查密钥并保存。

本步骤最后一张截图中的 Endpoint 显示的是 Web Search API 地址；配置博查 MCP 时请以文字中的 `https://mcp.bochaai.com/mcp` 为准。

![在 Tools 中选择 MCP Client Tool](/images/integrations/n8n/img_5.png)

![打开 MCP Client Tool 配置窗口](/images/integrations/n8n/img_6.png)

![配置 Bearer Auth Account](/images/integrations/n8n/img_7.png)

![保存 MCP Client Tool 配置](/images/integrations/n8n/img_8.png)

### 5. 使用博查 MCP

回到对话窗口并直接提问，模型会调用博查 MCP 进行联网搜索。

![在对话中使用博查 MCP 搜索](/images/integrations/n8n/img_9.png)

## 移除博查 MCP

在对话框中点击 **MCP Client**，打开工具设置，再点击删除按钮移除。

![打开已添加的 MCP Client 工具](/images/integrations/n8n/img_10.png)

![删除 MCP Client 工具](/images/integrations/n8n/img_11.png)
