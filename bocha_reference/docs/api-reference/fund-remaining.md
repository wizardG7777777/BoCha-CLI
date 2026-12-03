---
title: "余额查询"
description: "实时查询当前账户的可用余额。"
slug: "/api-reference/fund-remaining"
version: "1.0.0"
source: "https://api.bocha.cn/v1/fund/remaining"
---

# 余额查询

## 接口信息

- **请求方式**：`GET`
- **接口路径**：`/v1/fund/remaining`
- **完整地址**：`https://api.bocha.cn/v1/fund/remaining`

实时查询当前账户的可用余额。

## OpenAPI 定义

~~~yaml
/v1/fund/remaining:
    get:
      summary: 余额查询
      operationId: getFundRemaining
      # 余额页同样由原生 GET 地址卡展示调用入口，避免在简介内重复书写调用信息。
      description: 实时查询当前账户的可用余额。
      tags:
        - 账户
      responses:
        "200":
          description: 余额查询成功
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/FundRemainingResponse"
              example:
                success: true
                code: "200"
                msg: success
                data:
                  remaining: 10820856.78
                timestamp: 1739845090213
        "401":
          description: 鉴权失败，API Key 缺失或无效

    FundRemainingResponse:
      type: object
      properties:
        success:
          type: boolean
          description: 请求是否成功。
        code:
          type: string
          description: 业务状态码；成功时为字符串 `"200"`。
        msg:
          type: string
          description: 状态信息；成功时为 `success`。
        data:
          type: object
          properties:
            remaining:
              type: number
              format: double
              description: 账户余额，单位为元，保留两位小数。
        timestamp:
          type: integer
          format: int64
          description: 响应时间戳（毫秒）。

~~~
