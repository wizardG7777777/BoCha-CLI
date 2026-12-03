---
title: "阿里云云市场"
description: "在阿里云云市场开通博查搜索、获取 AppCode 并完成接口调试。"
slug: "/integrations/aliyun"
sidebarTitle: "阿里云云市场"
updated: "2026-10-09"
---

# 阿里云云市场

博查搜索 API 已上架阿里云云市场，可通过阿里云账号开通服务并调用搜索接口。本文以 **Web Search** 为例，介绍查找商品、开通试用、获取 AppCode 和调用 API 的流程。

## 找到博查搜索

### 步骤 1：进入 AI 应用市场

登录[阿里云](https://www.aliyun.com/)，在顶部导航栏点击 **AI 应用市场**。

![在阿里云顶部导航栏进入 AI 应用市场](/images/integrations/aliyun/01.png)

### 步骤 2：搜索博查搜索 API

在市场搜索框中输入 **博查搜索**，找到 **博查搜索API**，点击 **查看详情**。确认服务商为 **杭州博查搜索科技有限公司**。

也可以直接打开[博查搜索 API 商品页](https://market.aliyun.com/products/57124001/cmapi00069848.html)。

![搜索博查搜索并打开商品详情](/images/integrations/aliyun/02.png)

## 开通服务

### 步骤 1：选择套餐

进入商品详情页，按需求选择套餐版本、配额和有效期。下面以截图中的 **免费试用** 为例。

页面下方的 **API 调试** 区域提供接口文档和请求示例，便于在开通前了解调用方式。

![博查搜索 API 商品详情、套餐选择与 API 调试入口](/images/integrations/aliyun/03.png)

> 截图中的价格、试用配额和有效期仅展示当时的页面内容，实际可选套餐及试用资格以账号当前页面为准。

### 步骤 2：确认开通

点击 **免费试用**，在弹窗中核对配额和有效期，阅读并同意相关协议后，点击 **开通免费试用**。

如需购买付费套餐，在商品页选择相应版本，并按页面提示完成下单与支付。

![确认免费试用信息并开通服务](/images/integrations/aliyun/04.png)

## 获取调用凭证

开通后，进入云市场 **买家中心 → 我的服务**，找到 **博查搜索API**。在服务卡片中查看状态、到期时间、剩余用量和调用凭证；若仍显示“开通中”，待开通完成后再调试。

| 信息 | 用途 |
| --- | --- |
| AppCode | 本文请求示例使用的简单身份认证凭证。 |
| AppKey、AppSecret | 签名认证使用的凭证；选择该方式时，参考商品页对应说明。 |
| 剩余用量、已使用量、总用量 | 查看当前套餐的使用情况。 |
| 接口、调试 | 查看接口信息或进入 API 调试页面。 |

复制当前服务的 **AppCode**，保存到应用的环境变量或密钥配置中。AppCode、AppSecret 不应写入公开代码、日志或截图。

## 调试 Web Search API

### 步骤 1：填写搜索参数

在“我的服务”中点击 **调试**，或回到商品详情页的 **API 调试** 区域，选择 **BochaWebSearch**。

展开 **请求参数（Body）**，填写搜索内容，例如：

```json
{
  "query": "天空为什么是蓝的",
  "count": 10,
  "freshness": "noLimit",
  "summary": true
}
```

其中 `query` 是搜索词；其他参数的含义和可选值可在当前商品页的 **接口文档** 中查看。

### 步骤 2：查看请求示例并发起请求

点击 **请求示例**，选择需要的语言，按照示例配置当前服务的 AppCode，然后点击 **发起请求**。在 **调用结果** 中检查实际返回内容；“成功响应”标签展示的是响应示例，不能代替本次调用结果。

![查看 BochaWebSearch 请求参数、鉴权方式和代码示例](/images/integrations/aliyun/05.png)

商品截图中的调用信息如下：

| 配置项 | 值 |
| --- | --- |
| 请求方法 | `POST` |
| 请求地址 | `https://bocha.market.alicloudapi.com/v1/web-search` |
| Authorization | `APPCODE <你的 AppCode>`，中间保留一个半角空格。 |
| Content-Type | `application/json; charset=UTF-8` |

鉴权格式也可参阅[阿里云 AppCode 调用说明](https://help.aliyun.com/zh/api-gateway/traditional-api-gateway/user-guide/call-an-api-operation-by-using-an-appcode)。

### 步骤 3：在应用中调用

下面是与商品页请求示例对应的 cURL 写法。将占位值替换为自己的 AppCode 后，在本地终端执行：

```bash
# 填入阿里云云市场“我的服务”中的 AppCode；请勿将真实凭证提交到代码仓库。
export ALIYUN_MARKET_BOCHA_APPCODE='your-appcode'

# 使用阿里云商品的调用地址，并在 APPCODE 与凭证之间保留一个半角空格。
curl --request POST \
  'https://bocha.market.alicloudapi.com/v1/web-search' \
  --header "Authorization: APPCODE ${ALIYUN_MARKET_BOCHA_APPCODE}" \
  --header 'Content-Type: application/json; charset=UTF-8' \
  --data '{"query":"天空为什么是蓝的","count":10,"freshness":"noLimit","summary":true}'
```

检查实际响应是否返回与搜索词相关的结果，再将同样的请求接入后端服务或工作流。使用一段时间后，可回到 **我的服务** 查看套餐余量和有效期。

## 常见问题

- **找不到已开通的服务**：确认登录的是开通时使用的阿里云账号，并检查“我的服务”中的筛选条件。
- **提示鉴权失败**：检查 AppCode 是否完整、`Authorization` 是否使用 `APPCODE` 前缀，以及服务是否已开通且仍在有效期内。
- **能否使用博查AI开放平台 API Key**：本文使用阿里云云市场的调用地址和 AppCode。博查AI开放平台的 API Key 不能直接替换此处的 AppCode。
- **是否支持 MCP**：商品页另有 MCP 入口。本文说明 API 调用流程，MCP 配置请以该入口生成的信息和接入说明为准。
