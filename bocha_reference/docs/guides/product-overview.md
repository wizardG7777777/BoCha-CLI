---
title: "产品速览"
description: "博查搜索 API 产品矩阵、开发者工具、生态集成与云市场的能力总览。"
slug: "/guides/product-overview"
sidebarTitle: "产品速览"
updated: "2026-10-09"
---

# 产品速览

## API 产品矩阵


<div className="bocha-demo-grid bocha-demo-grid--apis">
  <section className="bocha-demo-card bocha-demo-card--api">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="search" size={18} /></span>
      <span className="bocha-demo-api-title">Web Search</span>
      <Badge color="blue" size="xs">POST</Badge>
    </div>
    <p className="bocha-demo-path">/v1/web-search</p>
    <p>从全网搜索任何网页信息和网页链接，结果准确、摘要完整，更适合 AI 使用；可配置搜索时间范围、是否显示摘要，支持按分页获取更多结果。</p>
    <a className="bocha-demo-cta" href="/api/web-search">查看接口文档 <span aria-hidden="true">→</span></a>
  </section>

  <section className="bocha-demo-card bocha-demo-card--api">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="sparkles" size={18} /></span>
      <span className="bocha-demo-api-title">AI Search</span>
      <Badge color="blue" size="xs">POST</Badge>
    </div>
    <p className="bocha-demo-path">/v1/ai-search</p>
    <p>调用 AI 搜索回答用户问题，返回网页、图片、多模态参考源（模态卡）、总结答案和追问问题。</p>
    <a className="bocha-demo-cta" href="/api/ai-search">查看接口文档 <span aria-hidden="true">→</span></a>
  </section>

  <section className="bocha-demo-card bocha-demo-card--api">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="route" size={18} /></span>
      <span className="bocha-demo-api-title">Bocha Jev</span>
      <Badge color="blue" size="xs">POST</Badge>
    </div>
    <p className="bocha-demo-path">/v1/systemone</p>
    <p>根据共享上下文执行候选选择、等级评分或真假判断，返回结构化决策结果。</p>
    <a className="bocha-demo-cta" href="/api/bocha-jev">查看接口文档 <span aria-hidden="true">→</span></a>
  </section>
</div>

## 开发者生态与工具


<div className="bocha-demo-grid bocha-demo-grid--tools">
  <section className="bocha-demo-card bocha-demo-card--resource">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="plug" size={18} /></span>

### MCP

    </div>
    <p>通过 MCP 将博查搜索接入 Claude Desktop、Cursor、Windsurf 等客户端。</p>
    <a className="bocha-demo-cta" href="/tools/mcp">查看 MCP 文档 <span aria-hidden="true">→</span></a>
  </section>

  <section className="bocha-demo-card bocha-demo-card--resource">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="blocks" size={18} /></span>

### Skills

    </div>
    <p>将博查 Web Search 封装为可复用的 Agent 联网搜索技能，为回答补充实时信息与来源链接。</p>
    <a className="bocha-demo-cta" href="/tools/skills">查看 Skills 文档 <span aria-hidden="true">→</span></a>
  </section>
</div>

## 生态集成与云市场


<div className="bocha-demo-grid bocha-demo-grid--ecosystem">
  <section className="bocha-demo-card bocha-demo-card--resource">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="workflow" size={18} /></span>

### AI 框架与低代码

    </div>
    <p>在 DeepSeek Harness、Trae Work、豆包工作、Dify 和 n8n 中接入博查搜索，为智能体与工作流补充实时信息和来源链接。</p>
  </section>

  <section className="bocha-demo-card bocha-demo-card--resource">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="cloud" size={18} /></span>

### 主流云平台

    </div>
    <p>通过阿里云云市场订购搜索 API；在火山方舟中接入博查搜索 MCP；或通过华为云云市场选购搜索服务。</p>
  </section>

  <section className="bocha-demo-card bocha-demo-card--resource">
    <div className="bocha-demo-card-heading">
      <span className="bocha-demo-icon" aria-hidden="true"><Icon icon="receipt" size={18} /></span>

### 企业级账单

    </div>
    <p>通过支付宝 A2A 在 Agent 中按次付费使用博查搜索，确认账单并完成支付后获取搜索结果。</p>
  </section>
</div>

## 典型应用场景


<div className="bocha-demo-grid bocha-demo-grid--scenarios">
  <section className="bocha-demo-card bocha-demo-card--scenario">

### RAG 知识库检索增强

全网实时信息注入知识库，提供高置信度召回与事实溯源支撑。

  </section>

  <section className="bocha-demo-card bocha-demo-card--scenario">

### AI 智能体自主联网

通过 Web Search 与 AI Search 为智能体注入实时互联网世界知识。

  </section>

  <section className="bocha-demo-card bocha-demo-card--scenario">

### 垂直场景深度问答

AI Search 直接返回融合全网最新资讯的结构化富答案与带溯源角标引用。

  </section>

  <section className="bocha-demo-card bocha-demo-card--scenario">

### 代码助手与实时分析

为 Cursor / Windsurf 等 IDE 注入最新技术文档、报错解答与代码参考。

  </section>
</div>
