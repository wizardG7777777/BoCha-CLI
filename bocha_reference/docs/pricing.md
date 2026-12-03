---
title: "定价"
description: "博查AI开放平台的计费方式与用量限制。"
slug: "/pricing"
updated: "2026-09-24"
---

# 定价

## 概述

价格为国外同类产品的 1/3，响应时延0.15s，最高支持1000~2000QPS。

## 计费方式

计费方式为：**按量付费（按调用次数）和资源包方式**。

### 方式一：按量付费


<div className="bocha-pricing-table-scroll" role="region" aria-label="按量付费价格表" tabIndex={0}>
<table>
  <thead>
    <tr>
      <th>API 名称</th>
      <th className="bocha-pricing-code">Code</th>
      <th>返回结果</th>
      <th>目录价（元/每次调用）</th>
      <th>竞对产品</th>
      <th>同比优惠</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>Web Search API</td>
      <td className="bocha-pricing-code"><code>bocha-web-search</code><br />从全网搜索任何网页信息和网页链接，结果准确、摘要完整，更适合 AI 使用。<br />· 支持使用自然语言搜索<br />· 支持指定搜索的时间范围<br />· 支持指定搜索的网站范围<br />· 支持输出文本摘要</td>
      <td><strong>返回结果包含：</strong> 网页（标题、链接、片段、摘要、网站名称、网站图标、发布时间等）、图片</td>
      <td>￥0.036/次调用</td>
      <td>微软 Bing：￥108/千次调用</td>
      <td><strong className="bocha-pricing-discount">-67%</strong></td>
    </tr>
    <tr>
      <td>AI Search API</td>
      <td className="bocha-pricing-code"><code>bocha-ai-search</code><br />在搜索网页信息的基础上，动态返回垂直领域的模态卡。<br />可通过 answer、stream 等参数来控制是否返回大模型总结、是否启用流式输出。</td>
      <td><strong>返回结果包含：</strong> 网页、图片、模态卡（天气、百科、医疗、万年历、火车、星座属相、贵金属、汇率、油价、手机、股票、汽车等）、大模型总结、追问问题</td>
      <td>￥0.060/次调用</td>
      <td>竞对产品：￥180/千次调用（且不含图片、多模态内容源）<br />¥280/千次调用（且不含图片、多模态内容源）</td>
      <td><strong className="bocha-pricing-discount">-67%</strong></td>
    </tr>
    <tr>
      <td>Agent Search API</td>
      <td className="bocha-pricing-code"><code>bocha-agent-search</code></td>
      <td></td>
      <td><strong>内测免费</strong></td>
      <td>无同类产品</td>
      <td><strong>内测已结束</strong></td>
    </tr>
    <tr>
      <td rowSpan={3} style={{ verticalAlign: "middle" }}>Semantic Reranker API</td>
      <td className="bocha-pricing-code"><code>bocha-semantic-reranker-cn</code></td>
      <td></td>
      <td><strong>内测免费</strong></td>
      <td>Cohere：￥14.4/千次调用</td>
      <td><strong>内测额度已满</strong></td>
    </tr>
    <tr>
      <td className="bocha-pricing-code"><code>bocha-semantic-reranker-en</code></td>
      <td></td>
      <td><strong>内测免费</strong></td>
      <td>Cohere：￥14.4/千次调用</td>
      <td><strong>内测额度已满</strong></td>
    </tr>
    <tr>
      <td className="bocha-pricing-code"><code>gte-rerank</code></td>
      <td></td>
      <td>￥0.005/次调用</td>
      <td>Cohere：￥14.4/千次调用</td>
      <td><strong>2025年11月1日开始计费</strong></td>
    </tr>
  </tbody>
</table>
</div>

### 方式二：资源包

| 资源类型 | 资源包规格 | 总调用次数 | 资源包价格 | 折合单价（每千次调用） | 购买时长（资源包有效期） |
| --- | --- | --- | --- | --- | --- |
| Web Search API | 免费试用 | 1000次 | 0元 | - | 3个月 |
| Web Search API | 体验包 | 1000次 | 3.6元 | <strong className="bocha-pricing-trial">3.6元/千次</strong> | 3个月 |
| Web Search API | 标准包 | 1000次 | 36元 | 36元/千次 | 1年 |
| Web Search API | 套餐1 | 1万次 | 320元 | <strong className="bocha-pricing-discount">32元/千次</strong> | 1年 |
| Web Search API | 套餐2 | 10万次 | 3000元 | <strong className="bocha-pricing-discount">30元/千次</strong> | 1年 |
| Web Search API | 套餐3 | 100万次 | 28000元 | <strong className="bocha-pricing-discount">28元/千次</strong> | 1年 |
| Web Search API | 套餐4 | 1000万次 | 250000元 | <strong className="bocha-pricing-discount">25元/千次</strong> | 1年 |
| AI Search API | 标准包 | 1000次 | 60元 | 60元/千次 | 1年 |
| AI Search API | 套餐1 | 1万次 | 600元 | 60元/千次 | 1年 |
| AI Search API | 套餐2 | 10万次 | 6000元 | 60元/千次 | 1年 |
| AI Search API | 套餐3 | 100万次 | 60000元 | 60元/千次 | 1年 |

注：资源包用量超出后将会通过按量计费方式继续从账户余额中扣除，其中Web Search API为0.036元/次，AI Search API为0.060元/次。

## 用量限制

为了整体资源分配的公平性，同时防止恶意攻击，我们目前基于账户的累计充值金额进行速率限制，具体如下表，如有更高需求请加入博查交流群联系客服进行处理。

按累计充值金额指定QPS、QPM、QPD：

| 档位 | 累计充值金额 | 并发数（QPS） | 分钟请求数（QPM） | 每天请求数（QPD） |
| --- | --- | --- | --- | --- |
| Tier 0 | ￥0 | 1 | 30 | 1000 |
| Tier 1 | ￥10 | 5 | 200 | 10000 |
| Tier 2 | ￥100 | 10 | 500 | 100000 |
| Tier 3 | ￥500 | 30 | 2000 | 1000000 |
| Tier 4 | ￥5,000 | 请联系客服，最高支持 2000 QPS | 不限 | 不限 |
| Tier 5 | ￥20,000 | 请联系客服，最高支持 2000 QPS | 不限 | 不限 |
| Tier 6 | ￥100,000 | 请联系客服，最高支持 2000 QPS | 不限 | 不限 |

Tier 4~Tier 6，申请前一周单日调用量达到如下量级，即可**免费申请**对应QPS规格：

| QPS 规格        | 日调用量要求                       |
| --------------- | ---------------------------------- |
| 60QPS           | 1,000,000≤日调用次数＜1,500,000    |
| 100QPS          | 1,500,000≤日调用次数＜3,000,000    |
| 200QPS          | 3,000,000≤日调用次数＜10,000,000   |
| 500QPS          | 10,000,000≤日调用次数＜30,000,000  |
| 1000QPS         | 30,000,000≤日调用次数＜60,000,000  |
| 2000QPS         | 60,000,000≤日调用次数＜100,000,000 |

如需临时提升QPS，可以购买QPS扩展包（可叠加），计费规则如下：

| QPS 扩展包        | 扩展包价格     |
| ----------------- | -------------- |
| 1QPS              | 600元/月       |
| 10QPS             | 6000元/月      |
| 50QPS             | 28000元/月     |

<section className="bocha-faq-contact" aria-labelledby="bocha-pricing-contact-title">
  <p className="bocha-faq-contact-intro">如需了解定价、资源包或用量限制，请通过下方联系方式联系我们。</p>
  <div className="bocha-faq-contact-card">
    <h2 id="bocha-pricing-contact-title">联系我们</h2>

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
