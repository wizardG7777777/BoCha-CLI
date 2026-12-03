---
title: "错误码"
description: "博查搜索 API 的 HTTP 状态码、错误原因与处理建议。"
slug: "/error-codes"
sidebarTitle: "错误码"
updated: "2026-10-12"
---

# 错误码

当请求返回非成功状态时，可以先根据 HTTP 状态码和响应中的 `code`、`message`、`log_id` 定位问题。

## HTTP 状态码

| 状态码 | 含义 | 常见原因 | 处理建议 |
| --- | --- | --- | --- |
| 400 | 参数错误 | 缺少必填字段、类型错误或参数范围不合法 | 对照对应 API 的参数表修正请求 |
| 401 | 鉴权失败 | Authorization 缺失、格式错误或 Key 无效 | 检查 Bearer 前缀和当前账户 Key |
| 403 | 账户余额不足 | Web Search / AI Search 账户余额不足 | 检查账户余额，充值后重试 |
| 404 | 地址不存在 | 请求路径或方法错误 | 使用当前 API 文档中的完整地址 |
| 429 | 触发限流 | 超过 QPS、QPM 或 QPD 限制 | 降低请求速率，或联系支持调整额度 |
| 500 | 服务异常 | 服务端暂时不可用 | 记录 `log_id`，稍后重试并联系支持 |

## 响应字段

非成功响应（HTTP 4xx / 5xx）统一返回下面的结构。注意**字段名与成功响应不同**：错误信息在 `message` 字段，而不是 `msg`。

```json
{
  "code": "401",
  "message": "Invalid API KEY",
  "log_id": "request-id-from-response"
}
```

- `code`：HTTP 状态码的**字符串**形式，例如 `"400"`、`"401"`。成功响应中的 `code` 是整数 `200`。
- `message`：面向排查的错误信息，不要把它当作稳定的程序分支标识。
- `log_id`：联系技术支持时提供的请求追踪 ID。

> **Note**
>
> 成功响应（HTTP 200）的顶层字段是 `code` / `log_id` / `msg`，其中 `msg` 成功时通常为 `null`；
> 只有非成功响应才使用 `message` 字段，且此时 `code` 为字符串。各字段的完整结构以对应 API 参考页为准。


## 排查顺序

1. 确认请求地址、HTTP 方法和 `Content-Type` 与 API 文档一致。
2. 确认 Authorization 使用用户自己的 Key，且没有写入 URL 或日志。
3. 检查请求参数类型、必填项、分页和限速规则。
4. 仍然失败时保留状态码、响应体和 `log_id`，联系[技术支持邮箱](mailto:support@bochaai.com)。
