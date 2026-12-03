---
title: "火山方舟"
description: "通过火山方舟 Managed Agents 或 Responses API 接入博查搜索。"
slug: "/integrations/volcengine"
sidebarTitle: "火山方舟"
updated: "2026-10-09"
---

# 火山方舟

火山方舟是火山引擎的大模型服务平台。接入博查搜索后，可以让模型获取实时网页信息，为资料检索、行业调研和内容生成提供带来源的搜索结果。

博查搜索已上架火山引擎智能体工具商店。本文先介绍如何在工具商店开通博查 MCP，再通过 **Managed Agents 网页端**配置 Agent、创建 Session 并检查搜索调用。需要代码集成时，可参考后文的 Responses API 示例。

## 找到博查 MCP 服务

### 步骤 1：进入智能体工具商店

打开[火山引擎官网](https://www.volcengine.com/)，登录账号，点击顶部搜索框，输入 **工具商店**。

![火山引擎官网顶部搜索入口](/images/integrations/volcengine/01.png)

在搜索结果中选择 **智能体工具商店（ATS）**。也可以直接打开[智能体工具商店](https://www.volcengine.com/ats)。

![在官网搜索结果中选择智能体工具商店](/images/integrations/volcengine/02.png)

### 步骤 2：搜索博查

在工具商店的搜索框中输入 **博查**，点击搜索，找到 **博查-AI搜索** 服务卡片并进入详情页。截图中该服务标记为 **Remote**。

![在智能体工具商店中搜索并找到博查服务](/images/integrations/volcengine/03.png)

### 步骤 3：打开安装页面

在博查服务详情页点击 **安装**，准备选择接入平台并配置服务。

![在博查 MCP 服务详情页点击安装](/images/integrations/volcengine/04.png)

## 开通服务并获取 MCP 配置

### 步骤 1：选择火山方舟并配置博查 API Key

在 **安装** 页面选择 **火山方舟**，在 **高代码应用** 区域按提示开通服务。页面弹出 **开通 MCP 服务** 窗口后，填写 API Key。

先登录[博查AI开放平台](https://open.bocha.cn)获取博查 API Key，再按截图中的鉴权格式填写：

```text
Bearer <你的博查 API Key>
```

`Bearer` 后保留一个空格；尖括号及其中的提示文字应替换为实际密钥，不要重复添加 `Bearer` 前缀。

阅读窗口中的 AgentFusion 开通及跨服务授权说明，确认后点击 **授权并开通**。

![选择火山方舟并在开通窗口填写博查 API Key](/images/integrations/volcengine/05.png)

安装页右侧列出了两个搜索工具：

| 工具名称 | 用途 |
| --- | --- |
| `bocha_web_search` | 搜索网页信息，获取标题、链接、摘要等内容。 |
| `bocha_ai_search` | 结合搜索词语义获取搜索结果及结构化模态卡等信息。 |

### 步骤 2：生成并复制连接配置

开通后，按页面提示点击 **生成**，获取 **高代码应用** 区域中的 MCP 配置。点击配置框右上角的复制按钮，复制完整 JSON，保留其中的 `url` 和 `headers.X-API-KEY`，用于后续网页端配置。如果需要运行后文的 API 示例，再将完整 JSON 保存为 `bocha-mcp.json`。

![复制火山方舟高代码应用中的博查 MCP 连接配置](/images/integrations/volcengine/06.png)

截图中的配置包含以下字段：

| 配置项 | 说明 |
| --- | --- |
| `mcpServers.bocha_search` | 博查 MCP 服务的配置条目。 |
| `url` | 火山为当前服务生成的 MCP 访问地址；完整复制，不要使用截图中被截断的地址。 |
| `headers.X-API-KEY` | 访问该 MCP 服务所需的鉴权值；使用生成配置中的原值。 |

**开通窗口中的博查 API Key 与生成配置中的 `X-API-KEY` 用于不同环节，不能直接互换**。保存配置时保留完整的 `url` 和 `headers`；不要自行将 `X-API-KEY` 改为 `Authorization`，或给它添加 `Bearer` 前缀。

如果需要更换开通时填写的博查 API Key，可点击 **重新配置**，完成后重新复制当前连接配置。配置文件包含访问凭据，不要提交到公开代码仓库。

## 在 Managed Agents 中创建博查搜索 Agent

### 步骤 1：进入 Managed Agents

登录[火山方舟控制台](https://ark.volcengine.com/)，点击左侧 **Managed Agents**。

![在火山方舟控制台进入 Managed Agents](/images/integrations/volcengine/07.png)

首次进入可能显示 **QuickStart** 引导页，可以通过模板快速构建 Agent。下图标出的“企业知识问答”模板挂载的是 `viking-knowledge-search`；本教程从左侧 **Agents** 页面手动创建博查搜索 Agent，无需选择该模板。

![Managed Agents 的 QuickStart 模板引导页](/images/integrations/volcengine/08.png)

如果账号提示服务未开通，先在 **开通管理 → Managed Agents** 中完成开通，并准备可用模型。控制台流程可参考[火山方舟 Managed Agents 官方教程](https://docs.volcengine.com/docs/ark/quick-start-console?lang=zh)。

### 步骤 2：创建 Agent 并填写基础信息

点击左侧 **Agents**，再点击右上角 **创建 Agent**。

![在 Agents 列表中点击创建 Agent](/images/integrations/volcengine/09.png)

在创建页填写基础信息并选择模型，可参考以下配置：

| 配置项 | 填写示例或说明 |
| --- | --- |
| 名称 | `bochasearch`，用于识别本次创建的 Agent。 |
| 显示名称 | 博查搜索助手。 |
| 描述 | 使用博查搜索检索网页资料，整理摘要并保留来源链接。 |
| 模型 | 选择账号可用且支持当前 Agent 工具调用的模型。 |
| System Prompt | 填写下方示例，明确何时使用博查，以及调用失败时如何处理。 |

```text
你是博查搜索助手。对于需要实时信息或来源核实的问题，调用已配置的 bocha MCP 搜索工具，并根据工具返回内容回答。
回答尽量包含来源标题、链接和简短摘要。
如果博查 MCP 不可用或调用失败，请明确说明，不要将其他搜索工具的结果表述为博查搜索结果。
```

继续向下找到 **能力扩展 → MCPs**，点击 **添加**。

![填写 Agent 基础信息并在能力扩展中添加 MCPs](/images/integrations/volcengine/10.png)

### 步骤 3：手动添加博查 MCP

在 **添加 MCPs** 弹窗中切换到 **手动输入**，点击 **＋添加**，新增一条配置。

![在添加 MCPs 弹窗中选择手动输入](/images/integrations/volcengine/11.png)

| 配置项 | 填写说明 |
| --- | --- |
| 名称 | `bocha`，与本教程的 Agent 提示词保持一致。 |
| URL | 粘贴工具商店生成配置中的完整 `url`，不要粘贴整段 JSON。 |
| 调用策略 | 截图中选择“完全访问”；根据需要设置该 MCP 的工具访问范围。 |

确认后点击弹窗右下角 **添加**。

![填写博查 MCP 名称、URL 和调用策略并添加](/images/integrations/volcengine/12.png)

返回创建页，确认 **MCPs** 下已出现并勾选 `bocha`，检查基础信息和模型配置，然后点击页面右下角 **创建**。

![确认博查 MCP 已加入 Agent 并点击创建](/images/integrations/volcengine/13.png)

### 步骤 4：配置 MCP 访问凭据

添加 URL 只完成了服务地址配置。工具商店生成的连接信息还包含 `headers.X-API-KEY`，调用该地址时需要同时携带此鉴权信息。

进入左侧 **Credentials Vault**，为该 MCP 配置访问凭据。按生成的 JSON 对应填写以下信息；这里列出的是配置含义，具体表单字段名称以控制台为准：

| 配置信息 | 对应值 |
| --- | --- |
| MCP 服务地址 | 与 Agent 中填写的完整 `url` 一致。 |
| 鉴权方式 | 自定义 Header / 请求头鉴权。 |
| Header 名称 | `X-API-KEY`。 |
| Header 值 | 生成配置中 `headers.X-API-KEY` 的原值，不额外添加 `Bearer`。 |

保存后，在创建 Session 时通过 **Credential** 选择对应凭据。方舟的凭据机制将 MCP 地址与密钥关联，在 Session 运行时注入鉴权，详见[官方凭据说明](https://docs.volcengine.com/docs/ark/build-github-agent-with-vaults?lang=zh)。

## 创建 Session 并在网页端验证

### 步骤 1：准备运行环境

点击左侧 **Environments**。如已有适用环境，可以复用；否则点击 **创建 Environment**，按表单要求配置并保存。

下图展示了一个已创建的 `test` 环境，运行方式为 **方舟托管**。环境定义用于 Session 的运行，具体配置可参考[官方控制台教程](https://docs.volcengine.com/docs/ark/quick-start-console?lang=zh)。

![创建或选择 Managed Agents 的运行环境](/images/integrations/volcengine/14.png)

### 步骤 2：为博查搜索 Agent 创建 Session

返回 **Agents** 列表，在已配置博查 MCP 的 Agent 所在行点击 **创建 Session**。

![在已配置博查 MCP 的 Agent 所在行创建 Session](/images/integrations/volcengine/15.png)

在 **创建 Session** 页面完成以下配置：

| 配置项 | 填写说明 |
| --- | --- |
| Session 名称 | 例如“博查搜索验证”。 |
| Agent 选择 | 确认选择了已配置博查 MCP 的 Agent 及对应版本。 |
| Credential | 选择上一节为同一 MCP 地址配置的访问凭据。 |
| Environment | 选择已创建的运行环境。 |

检查后点击右下角 **创建并进入调试**。

![创建 Session 并选择运行环境后进入调试](/images/integrations/volcengine/16.png)

### 步骤 3：发送搜索问题并检查工具记录

进入 Session 后，发送明确要求调用博查的问题，例如：

```text
请调用 bocha MCP 的 bocha_web_search，查询北京今天的天气，列出来源链接并简要总结。如果该工具不可用，请明确说明，不要使用其他搜索工具替代。
```

运行后查看事件列表，可切换 **预览模式 / 调试模式**，打开工具事件详情，核对实际工具名称、输入、返回内容及错误信息。

![Session 调试界面及工具调用记录示例，尚不能证明博查 MCP 调用成功](/images/integrations/volcengine/17.png)


## 通过 Responses API 调用（可选）

本节适用于直接在代码中调用方舟模型与博查 MCP，无需使用上一节的 Agent、Environment 或 Session ID。网页端体验可按第三、四节完成。

### 步骤 1：准备方舟 API Key 和模型

登录[火山方舟控制台](https://ark.volcengine.com/)，进入 **API Key 管理**，获取用于调用方舟模型的 API Key，并准备已开通且支持 MCP 工具调用的模型 ID 或推理接入点 ID。

模型及权限要求以[火山方舟 MCP 接入文档](https://docs.volcengine.com/docs/ark/mcp-remote-mcp?lang=zh)为准；方舟 API Key 的获取方式可参考[快速入门](https://docs.volcengine.com/docs/ark/quick-start?lang=zh)。

本流程涉及三处鉴权，填写位置如下：

| 凭据 | 使用位置 |
| --- | --- |
| 博查 API Key | 工具商店的“开通 MCP 服务”窗口，按页面要求填写 `Bearer <博查 API Key>`。 |
| 生成配置中的 `X-API-KEY` | 调用托管 MCP 服务时使用，由下方示例从配置文件读取。 |
| 火山方舟 API Key | 调用方舟 Responses API 时使用，与上述两项分开配置。 |

### 步骤 2：运行调用示例

以下示例使用 Python 3 标准库，无需安装额外依赖。将脚本保存为 `call_bocha_mcp.py`，与第二节保存的 `bocha-mcp.json` 放在同一目录。

示例将工具商店生成的 `url` 和 `headers` 转为 Responses API 的 MCP 工具配置。`mcpServers` 是客户端配置结构，不能直接作为方舟 API 的请求体提交；字段说明见[Responses API 参考](https://docs.volcengine.com/docs/ark/create-model-responses-api?lang=zh)。

```python
import json
import os
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import Request, urlopen

# 从脚本所在目录读取工具商店生成的完整配置，避免手工复制时遗漏地址或鉴权字段。
config_path = Path(__file__).resolve().with_name("bocha-mcp.json")
config = json.loads(config_path.read_text(encoding="utf-8"))
mcp = config["mcpServers"]["bocha_search"]

payload = {
    # 使用账号已开通且支持 MCP 的模型或推理接入点；通过环境变量传入。
    "model": os.environ["ARK_MODEL_ID"],
    "stream": True,
    "tools": [{
        "type": "mcp",
        "server_label": "bocha_search",
        "server_url": mcp["url"],
        # 原样转发生成配置中的请求头，其中包括 X-API-KEY。
        "headers": mcp["headers"],
        # 此示例仅开放网页搜索，并允许模型直接执行该搜索工具。
        "allowed_tools": {"tool_names": ["bocha_web_search"]},
        "require_approval": "never",
    }],
    "input": "请调用博查网页搜索，查找 Dify 官方工作流文档，列出 3 条结果，包含标题、链接和简短摘要。",
}

request = Request(
    "https://ark.cn-beijing.volces.com/api/v3/responses",
    data=json.dumps(payload, ensure_ascii=False).encode("utf-8"),
    headers={
        # 外层鉴权使用方舟 API Key，与 MCP 配置中的 X-API-KEY 分开。
        "Authorization": f"Bearer {os.environ['ARK_API_KEY']}",
        "Content-Type": "application/json",
        # 按方舟当前 MCP 文档要求附加此请求头。
        "ark-beta-mcp": "true",
    },
    method="POST",
)

try:
    # 逐行输出原始 SSE 事件，便于检查工具调用记录、失败信息和模型回答。
    # HTTP 请求成功不代表工具一定成功，仍需检查返回事件中的实际执行结果。
    with urlopen(request, timeout=180) as response:
        for line in response:
            print(line.decode("utf-8"), end="", flush=True)
except HTTPError as error:
    # 输出服务端错误正文，帮助区分方舟鉴权、模型权限和请求参数问题。
    print(f"HTTP {error.code}: {error.read().decode('utf-8', errors='replace')}")
    raise SystemExit(1)
```

在脚本所在目录打开终端，设置环境变量后运行。下面是 macOS / Linux 命令，运行前替换占位内容：

```bash
# 方舟 API Key 只填写密钥本身，脚本会添加 Bearer 前缀。
export ARK_API_KEY='替换为你的火山方舟 API Key'
# 填写账号已开通且支持 MCP 的模型 ID 或推理接入点 ID。
export ARK_MODEL_ID='替换为支持 MCP 的模型或接入点 ID'
python3 call_bocha_mcp.py
```

> 此代码示例依据方舟官方 API 文档与工具商店配置整理，尚未使用实际账号验证。Managed Agents 的网页端截图也不代表该 Responses API 示例已运行成功。

### 步骤 3：检查调用结果

运行后，终端会输出以 `event:`、`data:` 等内容组成的流式响应。检查工具调用记录和最终回答：

1. 是否成功获取博查工具列表，或出现 `bocha_web_search` 的调用记录。
2. 搜索工具是否成功返回内容，而不是鉴权失败、连接失败或其他错误。
3. 最终回答是否结合搜索结果提供了相关标题、来源链接和摘要。

只有出现真实的搜索工具调用并成功返回结果，才能确认本次调用链路可用；仅生成配置或模型直接回答，都不足以证明搜索执行成功。

## 常见问题

- **方舟体验页面找不到 MCP 入口**：进入 **Managed Agents → Agents → 创建 Agent → 能力扩展 → MCPs** 配置，并通过 Session 调试；也可以使用第五节的 Responses API 示例。“联网”开关也不能替代本文的博查 MCP 配置。
- **开通窗口提示鉴权失败**：检查博查 API Key 是否正确，是否按页面要求使用 `Bearer <API Key>` 格式，以及密钥前后是否有多余空格。
- **生成配置后仍无法连接 MCP**：重新复制完整的 `url` 和 `headers`，确认没有使用截图中的截断地址、掩码或旧配置；如更换了密钥，先完成重新配置。
- **方舟 API 返回鉴权或模型权限错误**：检查外层使用的方舟 API Key，以及模型或推理接入点是否已开通并支持 MCP。不要将博查 API Key 填入 `ARK_API_KEY`。
- **Agent 添加了 URL，仍提示未授权**：检查 Credentials Vault 是否配置了同一 MCP 地址的 `X-API-KEY`，并确认 Session 已选择对应 Credential。
- **存在多个同名 Agent，不确定用的是哪个**：按 Agent ID 和版本核对 MCP 配置，再创建或选择对应 Session。
- **回答声称使用了博查，但记录只有 `web_search`**：先展开工具详情确认来源；如果无法关联到博查 MCP，不能视为接入验证成功。检查 MCP 配置、凭据和 Session 绑定，再以明确指定博查工具的问题重试。
