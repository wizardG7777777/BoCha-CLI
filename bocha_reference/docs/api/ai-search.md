---
title: "AI Search"
description: "AI Search 接口的请求参数、流式响应、模态卡字段与调用示例。"
slug: "/api/ai-search"
sidebarTitle: "AI Search"
updated: "2026-09-28"
---

# AI Search

## API 简介

调用AI搜索回答用户问题，返回网页、图片、多模态参考源（模态卡）、总结答案和追问问题。搜索全网信息，同时根据搜索词自动获取垂域结构化数据，可开启大模型实时生成答案和追问问题，支持流式输出，每次搜索返回的参考网页最多支持50条（count50）。

## 搜索结果

- 网页：返回最多50条网页信息，含摘要。
- 图片：网页中附带的图片。
- 模态卡：例如天气、百科、医疗、万年历、火车、星座属相、贵金属、汇率、油价、手机、股票、汽车等。

### 模态卡_V2

模态卡类型如下：

| **更新日期** | **模态卡类型**                | **模态卡内容**   |
| ------------ | ----------------------------- | ---------------- |
| 2026/08/29   | baike_lite_v2                 | 百科轻量版       |
| 2026/08/29   | baike_common_v2               | 百科通用版       |
| 2026/08/29   | baike_pro_v2                  | 百科专业版       |
| 2026/08/29   | medical_common_v2             | 医疗通用版       |
| 2026/08/29   | medical_pro_v2                | 医疗专业版       |
| 2026/08/29   | weather_china_v2              | 国内天气         |
| 2026/08/29   | weather_international_v2      | 国际天气         |
| 2026/08/29   | calendar_v2                   | 日历             |
| 2026/08/29   | train_line_v2                 | 火车线路         |
| 2026/08/29   | train_station_common_v2       | 火车站通用版     |
| 2026/08/29   | train_station_pro_v2          | 火车站专业版     |
| 2026/08/29   | star_chinese_zodiac_animal_v2 | 十二生肖         |
| 2026/08/29   | star_chinese_zodiac_v2        | 生肖运势         |
| 2026/08/29   | star_western_zodiac_sign_v2   | 十二星座         |
| 2026/08/29   | star_western_zodiac_v2        | 星座运势         |
| 2026/08/29   | gold_price_v2                 | 黄金价格         |
| 2026/08/29   | gold_price_trend_v2           | 黄金价格走势     |
| 2026/08/29   | gold_price_futures_trend_v2   | 黄金期货价格走势 |
| 2026/08/29   | exchangerate_v2               | 汇率             |
| 2026/08/29   | oil_price_v2                  | 油价             |
| 2026/08/29   | phone_v2                      | 手机号码归属地   |
| 2026/08/29   | stock_v2                      | 股票             |
| 2026/08/29   | car_common_v2                 | 汽车通用版       |
| 2026/08/29   | car_pro_v2                    | 汽车专业版       |

### 模态卡_V1（已下线）

模态卡类型如下：

| **更新日期** | **模态卡类型**        | **模态卡内容**                     |
| ------------ | --------------------- | ---------------------------------- |
| 2025/01/03   | weather（天气）       | 国内天气、国际天气                 |
| 2025/01/03   | baike（百科）         | 百科类内容                         |
| 2025/01/03   | medical（医疗）       | 医疗权威内容                       |
| 2025/01/03   | calendar（万年历）    | 日历                               |
| 2025/01/03   | train（火车）         | 火车交通车次（含票价）、火车时刻表 |
| 2025/01/03   | star（星座属相）      | 星座运势、属相等                   |
| 2025/01/03   | gold（贵金属）        | 金价、期货价格等                   |
| 2025/01/03   | exchangerate（汇率）  | 汇率信息                           |
| 2025/01/03   | oil（油价）           | 油价信息                           |
| 2025/01/03   | phone（手机参数对比） | 手机参数、手机参数对比             |
| 2025/01/03   | stock（股票）         | 股票信息                           |
| 2025/01/03   | car（汽车）           | 汽车内容，包括车型库和汽车品牌     |

模态卡是指搜索引擎中，根据用户不同的搜索词，动态显示的更深层次的信息。例如当用户搜索：北京天气时返回天气卡，搜索日期时返回日历卡：

- 天气卡：

![天气模态卡示例](/images/api/aiSearch/img.png)

- 日历卡：

![日历模态卡示例](/images/api/aiSearch/img_1.png)

**2024年11月13日起，抖音视频需要配合SDK才能唤起视频播放，因此返回结果中的douyin object将不再提供原始视频播放链接及部分播放数据，请悉知。**

## API 接口

> 接口域名：https://api.bocha.cn
>
> EndPoint：https://api.bocha.cn/v1/ai-search

## 调用方式

### 请求方式

POST

### 请求参数

**请求头**

| **参数**      | **取值**         | **说明**                                              |
| ------------- | ---------------- | ----------------------------------------------------- |
| Authorization | Bearer \{API KEY\} | 鉴权参数，示例：Bearer xxxxxx                         |
| Content-Type  | application/json | 解释请求正文的方式。                                  |
| Connection    | keep-alive       | 网络连接在当前请求/响应后是否应保持打开状态或应关闭。 |
| Accept        | `*/*`            | 客户端可以接受的媒体类型。设置为 `*/*` 接受所有类型。 |

**请求体**

| **参数**  | **类型** | **必填** | **说明**                                                     |
| --------- | -------- | -------- | ------------------------------------------------------------ |
| query     | String   | 是       | 用户的搜索内容。                                             |
| freshness | String | 否 | 搜索指定时间范围内的网页：`oneDay`（一天内）、`oneWeek`（一周内）、`oneMonth`（一个月内）、`oneYear`（一年内）、`noLimit`（不限，默认）。 |
| include | String | 否 | 限定搜索站点，支持根域名或子域名；多个域名用竖线或逗号分隔，最多 100 个。例如 `qq.com,m.163.com`。也可以在 `query` 中使用 `site:` 限定范围。 |
| count     | Int      | 否       | 每次搜索返回搜索结果的数量，最多50条。默认10条。（返回的结果数量有可能小于指定的count值） |
| answer | Boolean | 否 | 是否使用大模型回答，默认 `true`。设为 `false` 时不返回总结答案和追问问题。 |
| stream | Boolean | 否 | 是否流式返回，默认 `false`（一次返回完整响应）。设为 `true` 时逐条返回事件，客户端需要按消息类型组装结果。 |

### 非流式返回

**响应内容**

当使用非流式响应时，在大模型生成了所有要返回的内容后，将返回的消息发送给客户端，调用者无需拼接返回内容。但客户端必须等待整个数据加载完毕才能处理它。

| **参数**        | **类型**     | **说明**                                                     |
| --------------- | ------------ | ------------------------------------------------------------ |
| conversation_id | String       | 会话 ID。                                                    |
| messages        | List\<Object> | 全部消息都处理完成后，以 JSON 数组形式返回。详情请参考流式返回中 **Message** **Object** 消息结构的具体说明。 |
| code            | Integer      | 状态码。200 代表调用成功。                                   |
| msg             | String       | 状态信息。                                                   |

**响应示例**

**请求**

```bash
curl --location 'https://api.bocha.cn/v1/ai-search' \
--header 'Authorization: Bearer sk-xxxxxxxx' \
--header 'Content-Type: application/json' \
--data '{
  "query": "西瓜的功效与作用",
  "freshness": "noLimit",
  "answer": false,
  "stream": false
}'
```

**返回**

```json
{
  "code": 200,
  "log_id": "e47a7cdb4998c002",
  "conversation_id": "c9bbdb5aecec4d9d941a605700d5813c",
  "messages": [
    {
      "role": "assistant",
      "type": "source",
      "content_type": "webpage",
      "content": "{\"webSearchUrl\":\"https://bochaai.com/search?q=北京天气\",\"value\":[{\"id\":\"https://api.bochaai.com/v1/#WebPages.0\",\"name\":\"北京天气预报 – 北京\",\"url\":\"https://www.weather.com.cn/beijing/\",\"displayUrl\":\"https://www.weather.com.cn/beijing/\",\"snippet\":\"未来6小时预报 20:00-23:00 23:00-02:00 站名 天气现象 气温(℃) 风向 风速 降水(mm) 湿度(%) 顺义 晴间多云 25-22 东南风 2､3级 null 45 海淀 晴\",\"summary\":\"未来6小时预报 20:00-23:00 23:00-02:00 站名 天气现象 气温(℃) 风向 风速 降水(mm) 湿度(%) 顺义 晴间多云 25-22 东南风 2、3级 null 45 海淀 晴间多云 24-21 偏南风 2、3级 null 35 延庆 晴间多云 21-18 偏东风 1、2级 null 45 密云 晴间多云 23-20 偏南风 2、3级 null 35 怀柔 晴间多云 24-21 偏南风 1、2级 null 45 平谷 晴间多云 23-20 东南风 2、3级 null 45 通州 晴间多云 22-20 偏南风 2、3级 null 45 朝阳 晴间多云 25-22 偏南风 2、3级 null 35 昌平 晴间多云 24-21 东南风 1、2级 null 45 门头沟 晴间多云 24-21 偏南风 2、3级 null 45 北京 晴间多云 24-21 偏南风 2、3级 null 35 石景山 晴间多云 24-21 偏南风 2、3级 null 45 丰台 晴间多云 24-21 偏南风 2、3级 null 35 大兴 晴间多云 24-21 偏南风 2、3级 null 35 房山 晴间多云 23-20 偏南风 2、3级 null 45 天安门 晴间多云 25-22 偏南风 2、3级 null 35 西城 晴间多云 24-22 偏南风 2、3级 null 35 东城 晴间多云 24-21 偏南风 2、3级 null 35 发布单位:北京市气象台 发布时间:2018-05-09 20:00 站名 天气现象 气温(℃) 风向 风速 降水(mm) 湿度(%) 顺义 晴间多云 22-19 东南风 1、2级 null 55 海淀 晴间多云 21-18 偏南风 1、2级 null 55 延庆 晴间多云 18-15 偏东风 1、2级 null 55 密云 晴间多云 20-17 偏南风 2、3级 null 45 怀柔 晴间多云 21-18 偏北风 1、2级 null 55 平谷 晴间多云 20-18 偏东风 1、2级 null 45 通州 晴间多云 20-17 偏南风 2、3级 null 45 朝阳 晴间多云 22-19 偏南风 2、3级 null 45 昌平 晴间多云 21-19 东北风 1、2级 null 55 门头沟 晴间多云 21-18 西南风 2、3级 null 55\",\"siteName\":\"天气网\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.weather.com.cn/beijing/\",\"datePublished\":\"2025-06-27T18:00:00+08:00\",\"dateLastCrawled\":\"2025-06-27T18:00:00Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.1\",\"name\":\"北京今日最高气温30,回归“闷热模式”!分散性雷雨天气将延续至周末\",\"url\":\"https://so.html5.qq.com/page/real/search_news?docid=70000021_5106a7d25f490652\",\"displayUrl\":\"https://so.html5.qq.com/page/real/search_news?docid=70000021_5106a7d25f490652\",\"snippet\":\"北京今日最高气温30℃,回归“闷热模式”!分散性雷雨天气将延续至周末｡<p>北京市气象台13日6时发布:今天早晨至白天晴转多云,有分散性阵雨或雷阵雨,北转东风二三级,最高气温30℃;</p><p>夜间\",\"summary\":\"北京今日最高气温30℃,回归“闷热模式”!分散性雷雨天气将延续至周末｡<p>北京市气象台13日6时发布:今天早晨至白天晴转多云,有分散性阵雨或雷阵雨,北转东风二三级,最高气温30℃;</p><p>夜间多云,有分散性阵雨,东转北风二三级,最低气温22℃｡</p><p>今明两天(8月13日至14日),北京仍多分散性阵雨或雷阵雨,但总体雨量不大｡此外,今天开始,北京最高气温将再度回升至30℃左右,配合较高的湿度,闷热感明显｡</p><p>受冷空气和台风外围水汽输送共同影响,昨天,北京进入此次降雨过程最明显时段｡监测显示, 8月11日12时至13日06时,北京市平均降水量达38.4毫米,城区平均37.8毫米;最大降水量出现在密云区穆家峪,达206.3毫米｡</p><p>明天白天,北京多云,有分散性雷阵雨,北转南风2至3级,最高气温31℃;夜间多云转阴,有分散性雷阵雨,南转北风1至2级,最低气温23℃｡</p><p>预计到本周末,北京分散性雷阵雨天气仍会多发,市民需及时关注临近预报,外出随身携带雨具,注意交通安全,尽量避免前往山区､河道等危险区域｡此外,今天开始北京将回归“闷热模式”,市民在防范降雨的同时,也不能忽视防暑降温｡</p><p>交通方面,13日北京公交专用车道延续社会车辆通行临时措施,14日起恢复公交专用道限行政策｡13日起全市临时停驶公交线路陆续恢复运行,临时停航游船复航｡13日24时起,全市77条临时避险道路恢复常态化交通管理,各临时避险停车场同步结束避险保障及相关优惠政策｡S2线､S5线､S6线于13日恢复通车｡</p><p>(北京时间)</p>\",\"siteName\":\"企鹅号\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://so.html5.qq.com/page/real/search_news?docid=70000021_5106a7d25f490652\",\"datePublished\":\"2026-08-13T10:03:33+08:00\",\"dateLastCrawled\":\"2026-08-13T10:03:33Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.2\",\"name\":\"北京分散性雷雨天气将延续至周末,今天开始回归“闷热模式”\",\"url\":\"https://so.html5.qq.com/page/real/search_news?docid=70000021_9046a7d03e200352\",\"displayUrl\":\"https://so.html5.qq.com/page/real/search_news?docid=70000021_9046a7d03e200352\",\"snippet\":\"北京分散性雷雨天气将延续至周末,今天开始回归“闷热模式”｡<p>今明两天(8月13日至14日),北京仍多分散性阵雨或雷阵雨,但总体雨量不大｡此外,今天开始,北京最高气温将再度回升至30℃左右,配合较高\",\"summary\":\"北京分散性雷雨天气将延续至周末,今天开始回归“闷热模式”｡<p>今明两天(8月13日至14日),北京仍多分散性阵雨或雷阵雨,但总体雨量不大｡此外,今天开始,北京最高气温将再度回升至30℃左右,配合较高的湿度,闷热感明显｡</p><p>受冷空气和台风外围水汽输送共同影响,昨天,北京进入此次降雨过程最明显时段｡监测显示, 8月11日12时至13日06时,北京市平均降水量达38.4毫米,城区平均37.8毫米;最大降水量出现在密云区穆家峪,达206.3毫米｡</p><p><img src='http://qqpublic.qpic.cn/qq_public/0/28-2922113258-A5E3DC11496B3014132B22D22A08B9AA/0?fmt=jpg&size=38&h=412&w=550&ppv=1' data-aigc-mark='0'/></p><p>今天早晨,北京部分地区晴天回归｡(图/中国天气网 王晓)</p><p>今明两天,北京分散性降雨仍频繁上线;同时,最高气温将回归30℃左右,体感闷热｡根据北京市最新预报,今天早晨至白天,北京晴转多云,有分散性阵雨或雷阵雨,北转东风2至3级,最高气温30℃;夜间多云,有分散性阵雨,东转北风2至3级,最低气温22℃｡</p><p>明天白天,北京多云,有分散性雷阵雨,北转南风2至3级,最高气温31℃;夜间多云转阴,有分散性雷阵雨,南转北风1至2级,最低气温23℃｡</p><p>中国天气网提醒,预计到本周末,北京分散性雷阵雨天气仍会多发,市民需及时关注临近预报,外出随身携带雨具,注意交通安全,尽量避免前往山区､河道等危险区域｡此外,今天开始北京将回归“闷热模式”,市民在防范降雨的同时,也不能忽视防暑降温｡</p><p>来源:中国天气网</p>\",\"siteName\":\"企鹅号\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://so.html5.qq.com/page/real/search_news?docid=70000021_9046a7d03e200352\",\"datePublished\":\"2026-08-13T07:38:10+08:00\",\"dateLastCrawled\":\"2026-08-13T07:38:10Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.3\",\"name\":\"北京天气北京天气预报,蓝天,蓝天预报,雾霾,雾霾消散,天气预报一周,天气预报15天查询\",\"url\":\"https://www.weather.com.cn/html/weather/999999999.shtml\",\"displayUrl\":\"https://www.weather.com.cn/html/weather/999999999.shtml\",\"snippet\":\"北京天气北京天气预报,蓝天,蓝天预报,雾霾,雾霾消散,天气预报一周,天气预报15天查询｡北京 > 城区 07:30更新 | 数据来源 中央气象台 今天 7天 更长时间 天气日历 雷达图 11日(今天)\",\"summary\":\"北京 > 城区 07:30更新 | 数据来源 中央气象台 今天 7天 更长时间 天气日历 雷达图 11日(今天) 雷阵雨 32/23℃ <3级 12日(明天) 大雨 27/21℃ <3级 13日(后天) 中雨转雷阵雨 26/20℃ <3级 14日(周五) 雷阵雨 28/22℃ <3级 15日(周六) 雷阵雨 28/22℃ <3级 16日(周日) 雷阵雨 29/21℃ <3级 17日(周一) 晴 30/23℃ <3级 分时段预报 生活指数 报告蓝天 蓝天预报 蓝天预报综合天气现象、能见度、空气质量等因子,预测未来一周的天空状况。 天空蔚蓝 可见透彻蓝天,或有蓝天白云美景。 天空淡蓝 天空不够清澈,以浅蓝色为主。 天空阴沉 阴天或有雨雪,天空灰暗。 天空灰霾 出现霾或沙尘,天空灰蒙浑浊。 11时14时17时20时23时02时05时08时 Created with Raphaël 2.1.2 30℃31℃32℃29℃27℃24℃23℃23℃ 南风南风南风东南风北风北风东北风东北风 <3级<3级<3级<3级<3级<3级<3级<3级 最弱 紫外线指数 辐射弱,涂擦SPF8-12防晒护肤品。 减肥指数 天气闷热,坚持室内低强度运动。 易波动 健臻·血糖指数 血糖易波动,注意监测。 炎热 穿衣指数 建议穿短衫、短裤等清凉夏季服装。 不宜 洗车指数 有雨,雨水和泥水会弄脏爱车。 良 空气污染扩散指数 气象条件有利于空气污染物扩散。 最弱 紫外线指数 辐射弱,涂擦SPF8-12防晒护肤品。 减肥指数 春天快来了,雨天坚持室内运动吧。 易波动 健臻·血糖指数 气温多变,血糖易波动,请注意监测。 舒适 穿衣指数 建议穿长袖衬衫单裤等服装。 不宜 洗车指数 有雨,雨水和泥水会弄脏爱车。 优 空气污染扩散指数 气象条件非常有利于空气污染物扩散。 最弱 紫外线指数 辐射弱,涂擦SPF8-12防晒护肤品。 减肥指数 春天快来了,雨天坚持室内运动吧。 不易波动 健臻·血糖指数 天气条件不易引起血糖波动。 舒适 穿衣指数 建议穿长袖衬衫单裤等服装。 不宜 洗车指数 有雨,雨水和泥水会弄脏爱车。 优 空气污染扩散指数 气象条件非常有利于空气污染物扩散。 最弱 紫外线指数 辐射弱,涂擦SPF8-12防晒护肤品。 减肥指数 春天快来了,雨天坚持室内运动吧。 较易波动 健臻·血糖指数 血糖较易波动,注意监测。 热 穿衣指数 适合穿T恤、短薄外套等夏季服装。 不宜 洗车指数 有雨,雨水和泥水会弄脏爱车。 良 空气污染扩散指数 气象条件有利于空气污染物扩散。 最弱 紫外线指数 辐射弱,涂擦SPF8-12防晒护肤品。 减肥指数 春天快来了,雨天坚持室内运动吧。 较易波动 健臻·血糖指数 血糖较易波动,注意监测。 热 穿衣指数 适合穿T恤、短薄外套等夏季服装。 不宜 洗车指数 有雨,雨水和泥水会弄脏爱车。 良 空气污染扩散指数 气象条件有利于空气污染物扩散。 最弱 紫外线指数 辐射弱,涂擦SPF8-12防晒护肤品。 减肥指数 春天快来了,雨天坚持室内运动吧。 较易波动 健臻·血糖指数 血糖较易波动,注意监测。 热 穿衣指数 适合穿T恤、短薄外套等夏季服装。 不宜 洗车指数 有雨,雨水和泥水会弄脏爱车。 良 空气污染扩散指数 气象条件有利于空气污染物扩散。 很强 紫外线指数 涂擦SPF20以上,PA++护肤品,避强光。 减肥指数 春天不减肥,夏天徒伤悲。天气较舒适,快去运动吧。 易波动 健臻·血糖指数 血糖易波\",\"siteName\":\"天气网\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.weather.com.cn/html/weather/999999999.shtml\",\"datePublished\":\"2026-08-11T07:30:00+08:00\",\"dateLastCrawled\":\"2026-08-11T07:30:00Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.4\",\"name\":\"北京市天气预报\",\"url\":\"https://www.tianqiy.com/\",\"displayUrl\":\"https://www.tianqiy.com/\",\"snippet\":\"北京市天气预报 2026-08-13 09:10更新 12 优 多云 27 北风 4-5级 湿度 68% 降水 0 气压 1004 今天 29/22° 多云 明天 31/23° 多云 24小时天气预报\",\"summary\":\"北京市天气预报 2026-08-13 09:10更新 12 优 多云 27 北风 4-5级 湿度 68% 降水 0 气压 1004 今天 29/22° 多云 明天 31/23° 多云 24小时天气预报 08点 24° 09点 25° 10点 26° 11点 27° 12点 27° 13点 28° 14点 29° 15点 29° 16点 29° 17点 29° 18点 28° 19点 27° 20点 27° 21点 26° 22点 25° 23点 25° 00点 24° 01点 24° 02点 24° 03点 23° 04点 23° 05点 22° 06点 23° 07点 24° 7日天气预报 今天白天 多云29℃东北风 1-3级 08/13夜间多云22℃ 北风 1-3级 明天白天 多云31℃东风 1-3级 08/14夜间多云23℃ 西南风 1-3级 周六白天 雷阵雨31℃东北风 1-3级 08/15夜间多云21℃ 北风 1-3级 周日白天 雷阵雨30℃东南风 1-3级 08/16夜间多云19℃ 北风 1-3级 周一白天 多云31℃北风 1-3级 08/17夜间多云21℃ 北风 1-3级 周二白天 晴31℃东南风 1-3级 08/18夜间雷阵雨21℃ 东北风 1-3级 周三白天 雷阵雨30℃南风 1-3级 08/19夜间雷阵雨20℃ 北风 1-3级\",\"siteName\":\"www.tianqiy.com\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.tianqiy.com/\",\"datePublished\":\"2026-08-13T09:10:00+08:00\",\"dateLastCrawled\":\"2026-08-13T09:10:00Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.5\",\"name\":\"视频丨北京解除暴雨橙色预警 山区地质灾害风险仍较高\",\"url\":\"https://new.qq.com/rain/a/20260813A0449800?refer=cp_1009\",\"displayUrl\":\"https://new.qq.com/rain/a/20260813A0449800?refer=cp_1009\",\"snippet\":\"视频丨北京解除暴雨橙色预警 山区地质灾害风险仍较高｡昨晚8时,北京市解除暴雨橙色预警,并同步结束防汛二级应急响应｡本轮降雨过程中,密云､延庆等8个区出现大暴雨,其中最大降雨量出现在密云穆家峪,达到20\",\"summary\":\"视频丨北京解除暴雨橙色预警 山区地质灾害风险仍较高｡昨晚8时,北京市解除暴雨橙色预警,并同步结束防汛二级应急响应｡本轮降雨过程中,密云､延庆等8个区出现大暴雨,其中最大降雨量出现在密云穆家峪,达到206.2毫米｡预计未来三天,北京以多云天气为主,但局地仍有雷阵雨,最高气温在29℃至31℃之间｡气象部门提醒降雨虽已减弱,但山区土壤含水量依然很高,房山､门头沟等地发生地质灾害的风险仍然较高,公众应尽量避免前往山区､河道等危险区域｡\",\"siteName\":\"腾讯网\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://new.qq.com/rain/a/20260813A0449800?refer=cp_1009\",\"datePublished\":\"2026-08-13T08:41:09+08:00\",\"dateLastCrawled\":\"2026-08-13T08:41:09Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.6\",\"name\":\"北京的雨下哪了?\",\"url\":\"https://new.qq.com/rain/a/20260813A054D500?refer=cp_1009\",\"displayUrl\":\"https://new.qq.com/rain/a/20260813A054D500?refer=cp_1009\",\"snippet\":\"北京的雨下哪了?｡市水务局与市气象局今早7时解除山洪灾害风险黄色预警｡根据预报,今天京城天气以多云为主,午后至前半夜多分散性雷阵雨,但雨量不大｡另外,气温方面,今天最高气温将重回30℃,由于湿度较大,\",\"summary\":\"北京的雨下哪了?｡市水务局与市气象局今早7时解除山洪灾害风险黄色预警｡根据预报,今天京城天气以多云为主,午后至前半夜多分散性雷阵雨,但雨量不大｡另外,气温方面,今天最高气温将重回30℃,由于湿度较大,闷热感较明显,还请注意防暑降温｡来源 北京日报值班编辑 王丹妮\",\"siteName\":\"腾讯网\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://new.qq.com/rain/a/20260813A054D500?refer=cp_1009\",\"datePublished\":\"2026-08-13T10:06:35+08:00\",\"dateLastCrawled\":\"2026-08-13T10:06:35Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.7\",\"name\":\"北京市的实时天气信息\",\"url\":\"https://www.earthol.com/weather/city-9.html\",\"displayUrl\":\"https://www.earthol.com/weather/city-9.html\",\"snippet\":\"北京市的实时天气信息 实时天气:阴 温度26℃ 东风≤3级 空气湿度87% 北京市未来4天天气预报 星期三 2026-08-12 白天:大雨 最高温26℃ 东北风 夜间:中雨 最低温22℃ 东北风 星\",\"summary\":\"北京市的实时天气信息 实时天气:阴 温度26℃ 东风≤3级 空气湿度87% 北京市未来4天天气预报 星期三 2026-08-12 白天:大雨 最高温26℃ 东北风 夜间:中雨 最低温22℃ 东北风 星期四 2026-08-13 白天:雷阵雨 最高温29℃ 东风 夜间:多云 最低温22℃ 东风 星期五 2026-08-14 白天:雷阵雨 最高温31℃ 东南风 夜间:多云 最低温22℃ 东南风 星期六 2026-08-15 白天:多云 最高温31℃ 东南风 夜间:多云 最低温21℃ 东南风\",\"siteName\":\"地球在线\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.earthol.com/weather/city-9.html\",\"datePublished\":\"2026-08-12T17:03:04+08:00\",\"dateLastCrawled\":\"2026-08-12T17:03:04Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.8\",\"name\":\"北京天气预报15天\",\"url\":\"https://www.tianqi.com/beijing/15\",\"displayUrl\":\"https://www.tianqi.com/beijing/15\",\"snippet\":\"北京天气预报15天｡北京 天气预报15天 今日天气:北京市,多云,25℃32℃,北风1级,当前温度26℃｡ 2026年08月12日 星期三 丙午年六月三十 日 一 二 三 四 五 六 08-09星期日\",\"summary\":\"北京天气预报15天｡北京 天气预报15天 今日天气:北京市,多云,25℃32℃,北风1级,当前温度26℃｡ 2026年08月12日 星期三 丙午年六月三十 日 一 二 三 四 五 六 08-09星期日 晴 2430℃ 查看天气详情 08-10星期一 晴 2432℃ 查看天气详情 08-11星期二 多云 814℃ 查看天气详情 08-12周三 多云 2633℃ 查看天气详情 08-13周四 大雨转小雨 2426℃ 查看天气详情 08-14周五 小雨 2326℃ 查看天气详情 08-15周六 多云转阴 2230℃ 查看天气详情 08-16周日 阴转小雨 2229℃ 查看天气详情 08-17周一 晴 2231℃ 查看天气详情 08-18周二 多云转小雨 2331℃ 查看天气详情 08-19周三 小雨转多云 2431℃ 查看天气详情 08-20周四 小雨转晴 2330℃ 查看天气详情 08-21周五 多云转晴 2228℃ 查看天气详情 08-22周六 晴 2428℃ 查看天气详情 08-23周日 多云转阴 2333℃ 查看天气详情 08-24周一 晴转小雨 2533℃ 查看天气详情 08-25周二 小雨转中雨 2532℃ 查看天气详情 08-26周三 小雨转中度雾霾 21~33℃ 查看天气详情\",\"siteName\":\"天气网\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.tianqi.com/beijing/15\",\"datePublished\":\"2026-08-12T16:02:25+08:00\",\"dateLastCrawled\":\"2026-08-12T16:02:25Z\"},{\"id\":\"https://api.bochaai.com/v1/#WebPages.9\",\"name\":\"北京天气:晴转多云\",\"url\":\"http://www.sina.cn/news/detail/5330048279907467.html\",\"displayUrl\":\"http://www.sina.cn/news/detail/5330048279907467.html\",\"snippet\":\"气象北京 #天气预报# 今天夜间晴间多云,南转北风一二级,最低气温22℃;明天白天晴转多云,北转南风二三级,最高气温33℃｡明天夜间云量增多,有分散性雷阵雨,11日降水有所加强,请及时关注临近预报｡市\",\"summary\":\"气象北京 #天气预报# 今天夜间晴间多云,南转北风一二级,最低气温22℃;明天白天晴转多云,北转南风二三级,最高气温33℃｡明天夜间云量增多,有分散性雷阵雨,11日降水有所加强,请及时关注临近预报｡市气象台9日17时发布 \",\"siteName\":\"新浪网\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=http://www.sina.cn/news/detail/5330048279907467.html\",\"datePublished\":\"2026-08-09T17:00:00+08:00\",\"dateLastCrawled\":\"2026-08-09T17:00:00Z\"}],\"someResultsRemoved\":true}"
    },
    {
      "role": "assistant",
      "type": "source",
      "content_type": "image",
      "content": "{\"value\":[{\"name\":\"中国天气图片跑丢了\",\"thumbnailUrl\":\"http://i.weather.com.cn/images/cn/life/2015/01/05/EB677E5DE6D0CACAA04EA451F8D603CC.jpg\",\"contentUrl\":\"http://i.weather.com.cn/images/cn/life/2015/01/05/EB677E5DE6D0CACAA04EA451F8D603CC.jpg\",\"hostPageUrl\":\"https://www.weather.com.cn/html/weather/99999999.shtml\",\"hostPageDisplayUrl\":\"https://www.weather.com.cn/html/weather/99999999.shtml\",\"width\":0,\"height\":0},{\"name\":\"写有北京日报社区小板报字样的黑板插画\",\"thumbnailUrl\":\"https://q3.itc.cn/q_70/images03/20260809/486800489f8a4501a2363b0f39fb8350.jpeg\",\"contentUrl\":\"https://q3.itc.cn/q_70/images03/20260809/486800489f8a4501a2363b0f39fb8350.jpeg\",\"hostPageUrl\":\"https://m.sohu.com/a/1060564787_163278\",\"hostPageDisplayUrl\":\"https://m.sohu.com/a/1060564787_163278\",\"width\":0,\"height\":0},{\"name\":\"提示黑板插画\",\"thumbnailUrl\":\"https://q7.itc.cn/q_70/images03/20260809/c01fe9bbf50b4c08b720422e16f58732.jpeg\",\"contentUrl\":\"https://q7.itc.cn/q_70/images03/20260809/c01fe9bbf50b4c08b720422e16f58732.jpeg\",\"hostPageUrl\":\"https://m.sohu.com/a/1060564787_163278\",\"hostPageDisplayUrl\":\"https://m.sohu.com/a/1060564787_163278\",\"width\":0,\"height\":0},{\"name\":\"黑板上写着“新闻”\",\"thumbnailUrl\":\"https://q6.itc.cn/q_70/images03/20260809/9f8eba4902fe4a228bff88114db40769.jpeg\",\"contentUrl\":\"https://q6.itc.cn/q_70/images03/20260809/9f8eba4902fe4a228bff88114db40769.jpeg\",\"hostPageUrl\":\"https://m.sohu.com/a/1060564787_163278\",\"hostPageDisplayUrl\":\"https://m.sohu.com/a/1060564787_163278\",\"width\":0,\"height\":0},{\"name\":\"手机看新闻腾讯新闻\",\"thumbnailUrl\":\"https://inews.gtimg.com/newsapp_bt/0/0522140926837_6113/0\",\"contentUrl\":\"https://inews.gtimg.com/newsapp_bt/0/0522140926837_6113/0\",\"hostPageUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"hostPageDisplayUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"width\":0,\"height\":0},{\"name\":\"北京市气象台发布的8月9日至16日天气趋势图\",\"thumbnailUrl\":\"https://inews.gtimg.com/om_bt/O9ljJDpwFVwws27RdgMT4oe7aU_YPL__c8RXq7uCXbRFwAA/641\",\"contentUrl\":\"https://inews.gtimg.com/om_bt/O9ljJDpwFVwws27RdgMT4oe7aU_YPL__c8RXq7uCXbRFwAA/641\",\"hostPageUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"hostPageDisplayUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"width\":0,\"height\":0},{\"name\":\"海边巨浪拍打礁石\",\"thumbnailUrl\":\"https://inews.gtimg.com/news_ls/OdK-4aLGgNP7lU2PibaU65CF-hLZhWr-GQ-iIlvx7EkwAAA_870492/0\",\"contentUrl\":\"https://inews.gtimg.com/news_ls/OdK-4aLGgNP7lU2PibaU65CF-hLZhWr-GQ-iIlvx7EkwAAA_870492/0\",\"hostPageUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"hostPageDisplayUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"width\":0,\"height\":0},{\"name\":\"楼市新政印章与楼房模型\",\"thumbnailUrl\":\"https://inews.gtimg.com/om_ls/O_pbDN3E7NxjpscznIL3qpiKC4jKux8JI_pjnOxPrwPWAAA_870492/0\",\"contentUrl\":\"https://inews.gtimg.com/om_ls/O_pbDN3E7NxjpscznIL3qpiKC4jKux8JI_pjnOxPrwPWAAA_870492/0\",\"hostPageUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"hostPageDisplayUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"width\":0,\"height\":0},{\"name\":\"蓝天白云下黄色别墅\",\"thumbnailUrl\":\"https://inews.gtimg.com/om_ls/Os5ih43U4Zej5O4_IhN4YhJCci5M8SpG3ig_guF_jPni4AA_870492/0\",\"contentUrl\":\"https://inews.gtimg.com/om_ls/Os5ih43U4Zej5O4_IhN4YhJCci5M8SpG3ig_guF_jPni4AA_870492/0\",\"hostPageUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"hostPageDisplayUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"width\":0,\"height\":0},{\"name\":\"北京高层住宅楼外景\",\"thumbnailUrl\":\"https://inews.gtimg.com/news_ls/OkcrUcxfNMFshUEiyS-W0JaZoSRQ9IRsjLolIoOO3Vn-sAA_870492/0\",\"contentUrl\":\"https://inews.gtimg.com/news_ls/OkcrUcxfNMFshUEiyS-W0JaZoSRQ9IRsjLolIoOO3Vn-sAA_870492/0\",\"hostPageUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"hostPageDisplayUrl\":\"https://new.qq.com/rain/a/20260809A04G3400?refer=cp_1009\",\"width\":0,\"height\":0}]}"
    },
    {
      "role": "assistant",
      "type": "source",
      "content_type": "video",
      "content": "{}"
    },
    {
      "role": "assistant",
      "type": "source",
      "content_type": "weather_international_v2",
      "content": "[{\"id\":null,\"name\":\"中国北京天气预报_一周天气预报\",\"url\":\"\",\"displayUrl\":null,\"snippet\":\"# 国际天气预报：中国北京天气预报_一周天气预报\\n# 转跳地址：https://h5.weatherol.com.cn/tqgjhome.html?gjcityid=HUS4056989650000\\n\",\"summary\":\"# 国际天气预报：中国北京天气预报_一周天气预报\\n# 转跳地址：https://h5.weatherol.com.cn/tqgjhome.html?gjcityid=HUS4056989650000\\n# 更新时间：当地时间08月12日19:00\\n# 国家：中国\\n# 城市：北京\\n# 温度（摄氏度）：29\\n# 风力：2级\\n# 风向：东南风\\n# 日级天气预报：\\n\\n最高温度（摄氏度）：28\\n最低温度（摄氏度）：22\\n日期：2026-08-13\\n星期：周四\\n白天天气状态：阵雨\\n夜间天气状态：阵雨\\n当天天气状态：阵雨\\n风向：东南风\\n风力：2级\\n\\n最高温度（摄氏度）：29\\n最低温度（摄氏度）：22\\n日期：2026-08-14\\n星期：周五\\n白天天气状态：阵雨\\n夜间天气状态：阵雨\\n当天天气状态：阵雨\\n风向：东风\\n风力：2级\\n\\n最高温度（摄氏度）：33\\n最低温度（摄氏度）：23\\n日期：2026-08-15\\n星期：周六\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n风向：东南风\\n风力：2级\\n\\n最高温度（摄氏度）：33\\n最低温度（摄氏度）：25\\n日期：2026-08-16\\n星期：周日\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n风向：西北风\\n风力：2级\\n\\n最高温度（摄氏度）：29\\n最低温度（摄氏度）：20\\n日期：2026-08-17\\n星期：周一\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n风向：东北风\\n风力：2级\\n\\n最高温度（摄氏度）：29\\n最低温度（摄氏度）：19\\n日期：2026-08-18\\n星期：周二\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n风向：西南风\\n风力：2级\\n\\n最高温度（摄氏度）：31\\n最低温度（摄氏度）：21\\n日期：2026-08-19\\n星期：周三\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n风向：西南\",\"siteName\":\"天气\",\"siteIcon\":\"\",\"datePublished\":\"2026-08-13T10:26:42+08:00\"}]"
    },
    {
      "role": "assistant",
      "type": "source",
      "content_type": "weather_china_v2",
      "content": "[{\"id\":null,\"name\":\"北京天气预报_一周天气预报\",\"url\":\"https://www.weatherol.com.cn/home?id=101010100\",\"displayUrl\":\"https://www.weatherol.com.cn/home?id=101010100\",\"snippet\":\"# 天气预报：北京天气预报_一周天气预报\\n# 天气跳转地址：https://h5.weatherol.com.cn/tqhome.html?cityid=110000\\n# 天气预报实况转跳地址：htt\",\"summary\":\"# 天气预报：北京天气预报_一周天气预报\\n# 天气跳转地址：https://h5.weatherol.com.cn/tqhome.html?cityid=110000\\n# 天气预报实况转跳地址：https://h5.weatherol.com.cn/tqhappeing.html?cityid=110000\\n# 预警跳转地址：https://h5.weatherol.com.cn/tqalert.html?cityid=110000\\n# 分钟降水跳转地址：https://h5.weatherol.com.cn/tqrainfall.html?cityid=110000\\n# 台风预报跳转地址：https://h5.weatherol.com.cn/tqtyphoon.html?cityid=110000\\n# 更新时间：北京时间13日10:15\\n# 城市：北京\\n# 日级天气预报：\\n\\n日期：2026-08-12\\n星期：周三\\n最高温度（摄氏度）：26\\n最低温度（摄氏度）：22\\n白天天气状态：大雨\\n夜间天气状态：雷阵雨\\n当天天气状态：大雨转雷阵雨\\n白天风向：东北风\\n夜间风向：北风\\n当天风向：东北风\\n白天风级：微风\\n夜间风级：微风\\n当天风级：微风\\n尾号限行：3和8\\n湿度：91\\n日出时间：05:23\\n日落时间：19:16\\n\\n日期：2026-08-13\\n星期：周四\\n最高温度（摄氏度）：29\\n最低温度（摄氏度）：22\\n体感温度（摄氏度）：27\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n白天风向：东风\\n夜间风向：北风\\n当天风向：东风\\n白天风级：微风\\n夜间风级：微风\\n当天风级：微风\\n尾号限行：4和9\\n湿度：77\\n日出时间：05:24\\n日落时间：19:15\\n空气质量：32\\n\\n日期：2026-08-14\\n星期：周五\\n最高温度（摄氏度）：31\\n最低温度（摄氏度）：23\\n白天天气状态：\",\"siteName\":\"气象在线\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.weatherol.com.cn/home?id=101010100\",\"datePublished\":\"2026-08-13T10:26:42+08:00\"}]"
    }
  ]
}
```

### 流式返回

**响应内容**

当使用流式响应时，会实时增量返回消息内容。即大语言模型一生成返回消息就会将消息返回给客户端。

| **参数**        | **类型** | **说明**                                                     |
| --------------- | -------- | ------------------------------------------------------------ |
| event           | String   | 当前流式返回的数据包事件，不同 event 下，数据包会返回不同字段。 message：返回的消息内容 `data:{"event":"message","message":{"role":"assistant","type":"follow_up","content":"你觉得《三国演义》对中国历史和文化的影响有哪些？","content_type":"text"},"is_finish":true,"index":3,"conversation_id":"123","seq_id": 0}`done：正常结束标志  `data:{"event":"done"}`error：错误结束标志  `data:{"event":"error", "error_information":{"code": 具体错误码,"msg": 具体错误信息}}` |
| message         | Object   | **增量返回**的消息内容。 详情请参考返回参数内容中 **Message** 消息结构和**模态卡字段说明**。 |
| is_finish       | Boolean  | 当前 message 是否结束。 false：未结束 true：结束。注意当该值为 true 时仅表示一条完整的消息已经发送完成，不代表整个模型返回结束。 |
| index           | Integer  | 同一个 index 的增量返回属于同一条消息。                      |
| conversation_id | String   | 会话 ID。                                                    |
| seq_id          | Integer | 全部流式返回内容中，当前event的序号。从0开始。               |
| code            | Integer  | 状态码。 0 代表调用成功。 stream模式下，只有出错时的 error_information 里面才会出现 code |
| msg             | String   | 状态信息。 stream模式下，只有出错时的 error_information 里面才会出现 msg |

**Message Object**

| **参数**     | **类型** | **说明**                                                     |
| ------------ | -------- | ------------------------------------------------------------ |
| role | String | `user`：用户消息；`assistant`：博查返回的消息。 |
| type | String | `source`：参考源，无搜索结果时可不返回；`answer`：最终回答；`follow_up`：推荐问题。仅在 `role=assistant` 时使用。 |
| content | String | 消息内容。`content_type=text` 时为文本，其中 `type=answer` 的内容使用 Markdown 格式；`content_type` 为其他类型时，内容是 JSON 编码后的字符串。 |
| content_type | String | `text`、`webpage`、`image`、`video`、`douyin` 或模态卡类型。模态卡 V2 类型见上文“二、搜索结果”；已下线的 V1 类型见下方列表。 |

已下线的 V1 `content_type` 取值仅用于识别历史响应：

- 天气与百科：`weather_china`、`weather_international`、`baike_pro`。
- 医疗：`medical_common`、`medical_pro`。
- 日历与火车：`calendar`、`train_line`、`train_station_common`、`train_station_pro`。
- 星座与属相：`star_chinese_zodiac_animal`、`star_chinese_zodiac`、`star_western_zodiac_sign`、`star_western_zodiac`。
- 其他：`gold_price`、`gold_price_trend`、`gold_price_futures_trend`、`exchangerate`、`oil_price`、`phone`、`stock`、`car_common`、`car_pro`。

**Message Object 示例**

下面分别展示参考源对象，以及它作为流式消息的 `content` 返回时的格式。每个代码块均为独立的 JSON 示例，可单独复制；`content_type=text` 的消息直接读取文本内容。

**网页参考源：解码后的 `content`**

```json
{
    "id": "https://api.bing.microsoft.com/api/v7/#WebPages.0",
    "name": "每日科普|为啥天空是蓝色的？_人民号",
    "url": "https://mp.pdnews.cn/Pc/ArtInfoApi/article?id=37552812",
    "displayUrl": "https://mp.pdnews.cn/Pc/ArtInfoApi/article?id=37552812",
    "snippet": "太阳光接近水平射入大气层，阳光中的偏蓝光都因为瑞利散射而被散射到了我们看不到的角度，因此，天空就被印成了美丽的橙红色。 因为太阳位置和我们观测时所处位置的变化，天空也会呈现为十分美丽的渐变色。 朝阳升起时，随着太阳的角度越来越高，蓝光开始占领天空，于是天空由橙红转向蓝色。 夕阳落下时，随着太阳的角度越来越低，红橙光洒满天际，于是天空便映衬着十分美丽的晚霞，太阳本身也会在此时显得格外红。 说到这里，你大概会想问既然较短波长的光被散射得比较厉害，那么比蓝光波长更短的紫光呢？ 比它波长稍长一些的绿光呢？ 其实，这就与人类的眼睛以及大脑构造有关了。 事实上，天空中散射的紫光当然比蓝光多得多，但是很可惜，人眼并不能识别出它们。 人类是三色视觉，拥有三种识别颜色的视锥以及单色视杆。",
    "dateLastCrawled": "2024-06-30T11:11:00Z",
    "cachedPageUrl": "http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=5001627273276920&mkt=zh-CN&setlang=en-US&w=wsl35u7nrlziehuVZIhDtTBgTXH9L4rm",
    "language": "zh_chs",
    "isFamilyFriendly": true,
    "isNavigational": false
}
```

**网页参考源：流式事件**

```json
{
    "event": "message",
    "message": {
        "role": "assistant",
        "type": "source",
        "content_type": "webpage",
        "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.0\",\"name\":\"每日科普|为啥天空是蓝色的？_人民号\",\"url\":\"https://mp.pdnews.cn/Pc/ArtInfoApi/article?id=37552812\",\"displayUrl\":\"https://mp.pdnews.cn/Pc/ArtInfoApi/article?id=37552812\",\"snippet\":\"太阳光接近水平射入大气层，阳光中的偏蓝光都因为瑞利散射而被散射到了我们看不到的角度，因此，天空就被印成了美丽的橙红色。 因为太阳位置和我们观测时所处位置的变化，天空也会呈现为十分美丽的渐变色。 朝阳升起时，随着太阳的角度越来越高，蓝光开始占领天空，于是天空由橙红转向蓝色。 夕阳落下时，随着太阳的角度越来越低，红橙光洒满天际，于是天空便映衬着十分美丽的晚霞，太阳本身也会在此时显得格外红。 说到这里，你大概会想问既然较短波长的光被散射得比较厉害，那么比蓝光波长更短的紫光呢？ 比它波长稍长一些的绿光呢？ 其实，这就与人类的眼睛以及大脑构造有关了。 事实上，天空中散射的紫光当然比蓝光多得多，但是很可惜，人眼并不能识别出它们。 人类是三色视觉，拥有三种识别颜色的视锥以及单色视杆。\",\"dateLastCrawled\":\"2024-06-30T11:11:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=5001627273276920&mkt=zh-CN&setlang=en-US&w=wsl35u7nrlziehuVZIhDtTBgTXH9L4rm\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"
    },
    "index": 0,
    "conversation_id": "3884a14cd62d4c228194eefbad885e02",
    "seq_id": 0,
    "is_finish": false
}
```

**图片参考源：解码后的 `content`**

```json
{
    "webSearchUrl": "https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=678CDEA1B1B8BB1EB57466421C23E9AE8EE70039&FORM=IQFRBA",
    "name": "为什么天空是蓝色的原理（地球大气层为什么是蓝色，蓝天是如何形成的？） | 说明书网",
    "thumbnailUrl": "https://tse1-mm.cn.bing.net/th?id=OIP-C.9f9RwmII52Po_WqIC6lZegHaEo&pid=Api",
    "datePublished": "2022-10-27T06:52:00Z",
    "contentUrl": "https://www.shuomingshu.cn/wp-content/uploads/images/2022/10/27/d1525a40f3714fa19b860b65b807d0ff_2ioofc53dak.jpg",
    "hostPageUrl": "https://www.shuomingshu.cn/changshi/159108.html",
    "contentSize": "316482 B",
    "encodingFormat": "jpeg",
    "hostPageDisplayUrl": "https://www.shuomingshu.cn/changshi/159108.html",
    "width": 1920,
    "height": 1200,
    "thumbnail": {
        "height": 296,
        "width": 474
    }
}
```

**图片参考源：流式事件**

```json
{
    "event": "message",
    "message": {
        "role": "assistant",
        "type": "source",
        "content_type": "image",
        "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=678CDEA1B1B8BB1EB57466421C23E9AE8EE70039&FORM=IQFRBA\",\"name\":\"为什么天空是蓝色的原理（地球大气层为什么是蓝色，蓝天是如何形成的？） | 说明书网\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.9f9RwmII52Po_WqIC6lZegHaEo&pid=Api\",\"datePublished\":\"2022-10-27T06:52:00Z\",\"contentUrl\":\"https://www.shuomingshu.cn/wp-content/uploads/images/2022/10/27/d1525a40f3714fa19b860b65b807d0ff_2ioofc53dak.jpg\",\"hostPageUrl\":\"https://www.shuomingshu.cn/changshi/159108.html\",\"contentSize\":\"316482 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://www.shuomingshu.cn/changshi/159108.html\",\"width\":1920,\"height\":1200,\"thumbnail\":{\"height\":296,\"width\":474}}"
    },
    "index": 0,
    "conversation_id": "3884a14cd62d4c228194eefbad885e02",
    "seq_id": 0,
    "is_finish": false
}
```

**抖音参考源：解码后的 `content`**

```json
{
  "type": "short_video",
  "description": "为什么会有金灿灿的天空呢？ #原创动画 #轻漫计划#天空为什么是蓝色 #科普 #天空 @抖音青少年动画 @抖音动漫 @抖音知识 @抖音科普 @抖音青少年 #轻漫计划",
  "width": 540,
  "height": 960,
  "definition": "540p",
  "duration": 95,
  "size": 4412697,
  "creator": {
    "name": "珍妮马斯JellieMons",
    "avatar_url": "https://p3-open-sign.onewsimg.com/aweme-avatar/tos-cn-i-0813_oAGgICDnAbbAOBCAylseALSQAAeWU9A33ACLYg~tplv-tt-cs0:300:300.jpeg?lk3s=7b4e885f&scene=core&x-expires=1782909478&x-signature=J9ufTuon3KXaFoeoyuQ77wQ3GS4%3D",
    "followers_count": 52760
  },
  "interactions": {
    "read_count": 3363,
    "digg_count": 79,
    "share_count": 1,
    "comment_count": 0
  },
  "publish_time": 1708510845,
  "article_url": "https://feedcoop.douyin.com/d7337999632162816562/?biz_log=B6fXnNwwCKhTbtuG2PEqiKQdeLSmqZuZ5b1RLPHGs84ZKF3zxWAZfzFDqGcfNnVQPGkWaUa5Yp7FzZMPjzvxbEusgENh17pJQZQNwx3jMW7naT5ZfKbo345VGJkYqmStnhfFL2Vvcx5YTYbW1TUyrm8&group_id=7337999632162816562&label=torchlight&platform_source=1&utm_source=bochaaisearch_default_content",
  "content_url": "https://open.toutiao.com/video/url/?param=E3CDqwMWmNTSqVQDQRkJjCLnLjn9W3Cxk4rfrrWB3s2EtxDAVuspu8DL4S2ywGzyU3Q65e8VUERHPhq5fFU2AWELJNAdWW2NsstavEeq2oRK6haMooiTdcYf61qhJKDqg6dHuNzGFsu9ELGCAzG8NS6YttyVxyVCaNqyrsWc4K68iGTvGo47tVWoLKvS7FYVg9Mi4kEK2YARTjNM8Ey9gV623ZkBBdHd6dzGg&partner=bochaaisearch_default_content&version=3",
  "cover_images": [
    {
      "height": 1920,
      "width": 1080,
      "url": "https://p9-open-sign.onewsimg.com/tos-cn-p-0015/oEz1nbRFADsDQPnzdBlgeBtrQR9bAPFw2AflSz~tplv-obj.jpeg?lk3s=2c3e0c70&scene=torchlight&x-expires=1782909478&x-signature=DnylPFZ0Kh0YMMFaqgvapj8uJ2U%3D"
    }
  ]
}
```

**抖音参考源：流式事件**

```json
{
    "event": "message",
    "message": {
        "role": "assistant",
        "type": "source",
        "content_type": "douyin",
        "content": "{\"type\":\"short_video\",\"description\":\"为什么会有金灿灿的天空呢？ #原创动画 #轻漫计划#天空为什么是蓝色 #科普 #天空 @抖音青少年动画 @抖音动漫 @抖音知识 @抖音科普 @抖音青少年 #轻漫计划\",\"width\":540,\"height\":960,\"definition\":\"540p\",\"duration\":95,\"size\":4412697,\"creator\":{\"name\":\"珍妮马斯JellieMons\",\"avatar_url\":\"https://p3-open-sign.onewsimg.com/aweme-avatar/tos-cn-i-0813_oAGgICDnAbbAOBCAylseALSQAAeWU9A33ACLYg~tplv-tt-cs0:300:300.jpeg?lk3s=7b4e885f&scene=core&x-expires=1782909478&x-signature=J9ufTuon3KXaFoeoyuQ77wQ3GS4%3D\",\"followers_count\":52760},\"interactions\":{\"read_count\":3363,\"digg_count\":79,\"share_count\":1,\"comment_count\":0},\"publish_time\":1708510845,\"article_url\":\"https://feedcoop.douyin.com/d7337999632162816562/?biz_log=B6fXnNwwCKhTbtuG2PEqiKQdeLSmqZuZ5b1RLPHGs84ZKF3zxWAZfzFDqGcfNnVQPGkWaUa5Yp7FzZMPjzvxbEusgENh17pJQZQNwx3jMW7naT5ZfKbo345VGJkYqmStnhfFL2Vvcx5YTYbW1TUyrm8&group_id=7337999632162816562&label=torchlight&platform_source=1&utm_source=bochaaisearch_default_content\",\"content_url\":\"https://open.toutiao.com/video/url/?param=E3CDqwMWmNTSqVQDQRkJjCLnLjn9W3Cxk4rfrrWB3s2EtxDAVuspu8DL4S2ywGzyU3Q65e8VUERHPhq5fFU2AWELJNAdWW2NsstavEeq2oRK6haMooiTdcYf61qhJKDqg6dHuNzGFsu9ELGCAzG8NS6YttyVxyVCaNqyrsWc4K68iGTvGo47tVWoLKvS7FYVg9Mi4kEK2YARTjNM8Ey9gV623ZkBBdHd6dzGg&partner=bochaaisearch_default_content&version=3\",\"cover_images\":[{\"height\":1920,\"width\":1080,\"url\":\"https://p9-open-sign.onewsimg.com/tos-cn-p-0015/oEz1nbRFADsDQPnzdBlgeBtrQR9bAPFw2AflSz~tplv-obj.jpeg?lk3s=2c3e0c70&scene=torchlight&x-expires=1782909478&x-signature=DnylPFZ0Kh0YMMFaqgvapj8uJ2U%3D\"}]}"
    },
    "index": 3,
    "conversation_id": "56ec3222e5c04094a6f47271387a1407",
    "seq_id": 0,
    "is_finish": false
}
```

**响应示例**

**请求**

```bash
curl --location 'https://api.bocha.cn/v1/ai-search' \
--header 'Authorization: Bearer sk-xxxxxxxx' \
--header 'Content-Type: application/json' \
--data '{
  "query": "天空为什么是蓝色的",
  "stream": true
}'
```

**返回**

```text
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.0\",\"name\":\"\u6bcf\u65e5\u79d1\u666e|\u4e3a\u5565\u5929\u7a7a\u662f\u84dd\u8272\u7684\uff1f_\u4eba\u6c11\u53f7\",\"url\":\"https://mp.pdnews.cn/Pc/ArtInfoApi/article?id=37552812\",\"displayUrl\":\"https://mp.pdnews.cn/Pc/ArtInfoApi/article?id=37552812\",\"snippet\":\"\u592a\u9633\u5149\u63a5\u8fd1\u6c34\u5e73\u5c04\u5165\u5927\u6c14\u5c42\uff0c\u9633\u5149\u4e2d\u7684\u504f\u84dd\u5149\u90fd\u56e0\u4e3a\u745e\u5229\u6563\u5c04\u800c\u88ab\u6563\u5c04\u5230\u4e86\u6211\u4eec\u770b\u4e0d\u5230\u7684\u89d2\u5ea6\uff0c\u56e0\u6b64\uff0c\u5929\u7a7a\u5c31\u88ab\u5370\u6210\u4e86\u7f8e\u4e3d\u7684\u6a59\u7ea2\u8272\u3002 \u56e0\u4e3a\u592a\u9633\u4f4d\u7f6e\u548c\u6211\u4eec\u89c2\u6d4b\u65f6\u6240\u5904\u4f4d\u7f6e\u7684\u53d8\u5316\uff0c\u5929\u7a7a\u4e5f\u4f1a\u5448\u73b0\u4e3a\u5341\u5206\u7f8e\u4e3d\u7684\u6e10\u53d8\u8272\u3002 \u671d\u9633\u5347\u8d77\u65f6\uff0c\u968f\u7740\u592a\u9633\u7684\u89d2\u5ea6\u8d8a\u6765\u8d8a\u9ad8\uff0c\u84dd\u5149\u5f00\u59cb\u5360\u9886\u5929\u7a7a\uff0c\u4e8e\u662f\u5929\u7a7a\u7531\u6a59\u7ea2\u8f6c\u5411\u84dd\u8272\u3002 \u5915\u9633\u843d\u4e0b\u65f6\uff0c\u968f\u7740\u592a\u9633\u7684\u89d2\u5ea6\u8d8a\u6765\u8d8a\u4f4e\uff0c\u7ea2\u6a59\u5149\u6d12\u6ee1\u5929\u9645\uff0c\u4e8e\u662f\u5929\u7a7a\u4fbf\u6620\u886c\u7740\u5341\u5206\u7f8e\u4e3d\u7684\u665a\u971e\uff0c\u592a\u9633\u672c\u8eab\u4e5f\u4f1a\u5728\u6b64\u65f6\u663e\u5f97\u683c\u5916\u7ea2\u3002 \u8bf4\u5230\u8fd9\u91cc\uff0c\u4f60\u5927\u6982\u4f1a\u60f3\u95ee\u65e2\u7136\u8f83\u77ed\u6ce2\u957f\u7684\u5149\u88ab\u6563\u5c04\u5f97\u6bd4\u8f83\u5389\u5bb3\uff0c\u90a3\u4e48\u6bd4\u84dd\u5149\u6ce2\u957f\u66f4\u77ed\u7684\u7d2b\u5149\u5462\uff1f \u6bd4\u5b83\u6ce2\u957f\u7a0d\u957f\u4e00\u4e9b\u7684\u7eff\u5149\u5462\uff1f \u5176\u5b9e\uff0c\u8fd9\u5c31\u4e0e\u4eba\u7c7b\u7684\u773c\u775b\u4ee5\u53ca\u5927\u8111\u6784\u9020\u6709\u5173\u4e86\u3002 \u4e8b\u5b9e\u4e0a\uff0c\u5929\u7a7a\u4e2d\u6563\u5c04\u7684\u7d2b\u5149\u5f53\u7136\u6bd4\u84dd\u5149\u591a\u5f97\u591a\uff0c\u4f46\u662f\u5f88\u53ef\u60dc\uff0c\u4eba\u773c\u5e76\u4e0d\u80fd\u8bc6\u522b\u51fa\u5b83\u4eec\u3002 \u4eba\u7c7b\u662f\u4e09\u8272\u89c6\u89c9\uff0c\u62e5\u6709\u4e09\u79cd\u8bc6\u522b\u989c\u8272\u7684\u89c6\u9525\u4ee5\u53ca\u5355\u8272\u89c6\u6746\u3002\",\"dateLastCrawled\":\"2024-06-30T11:11:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=5001627273276920&mkt=zh-CN&setlang=en-US&w=wsl35u7nrlziehuVZIhDtTBgTXH9L4rm\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 0, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.1\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f\u770b\u4f3c\u5f88\u7b80\u5355\u7684\u95ee\u9898\uff0c\u4f46\u5230\u5e95\u4e3a\u4ec0\u4e48 ...\",\"url\":\"https://www.163.com/dy/article/IS74BSFT0511A3AG.html\",\"displayUrl\":\"https://www.163.com/dy/article/IS74BSFT0511A3AG.html\",\"snippet\":\"\u6709\u4eba\u53ef\u80fd\u4f1a\u8bf4\uff0c\u56e0\u4e3a\u5927\u6d77\u662f\u84dd\u8272\u7684\uff0c\u800c\u5730\u7403\u8868\u9762\u5927\u90e8\u5206\u90fd\u88ab\u6d77\u6c34\u8986\u76d6\uff0c\u5927\u6d77\u628a\u84dd\u8272\u5149\u7ebf\u53cd\u5c04\u5230\u5929\u7a7a\uff0c\u56e0\u6b64\u5929\u7a7a\u5c31\u662f\u84dd\u8272\u7684\u3002 \u8fd9\u79cd\u56de\u7b54\u5176\u5b9e\u662f\u4e0d\u6b63\u786e\u7684\u3002 \u8981\u60f3\u5f04\u6e05\u695a\u95ee\u9898\u7684\u672c\u8d28\uff0c\u6211\u4eec\u9996\u5148\u9700\u8981\u4ece\u592a\u9633\u7684\u989c\u8272\u8bf4\u8d77\u3002 \u4e3a\u4ec0\u4e48\u8981\u8bf4\u592a\u9633\u7684\u989c\u8272\u5462\uff1f \u56e0\u4e3a\u4e0a\u9762\u6240\u8bb2\u7684\u201c\u84dd\u8272\u5929\u7a7a\u201d\u662f\u6709\u524d\u63d0\u7684\uff0c\u53ea\u6709\u9633\u5149\u7a7f\u8fc7\u5927\u6c14\u5c42\u65f6\uff0c\u624d\u4f1a\u51fa\u73b0\u84dd\u8272\u7684\u5929\u7a7a\uff0c\u5728\u4e4c\u4e91\u5bc6\u5e03\u6216\u8005\u591c\u665a\uff0c\u5929\u7a7a\u5f53\u7136\u4e0d\u662f\u84dd\u8272\u7684\u3002 \u4e5f\u80fd\u591f\u770b\u51fa\uff0c\u5929\u7a7a\u4e4b\u6240\u4ee5\u662f\u84dd\u8272\u7684\uff0c\u4e0e\u592a\u9633\u5149\u6709\u7740\u5bc6\u5207\u5173\u7cfb\u3002 \u95ee\u9898\u6765\u4e86\uff0c\u592a\u9633\u5149\u4f3c\u4e4e\u4ec0\u4e48\u989c\u8272\u7684\uff1f \u5343\u4e07\u4e0d\u8981\u7528\u773c\u775b\u76f4\u63a5\u770b\u592a\u9633\uff0c\u88f8\u773c\u770b\u592a\u9633\u592a\u523a\u773c\u4e86\uff0c\u4f1a\u4f24\u5bb3\u6211\u4eec\u7684\u773c\u775b\u3002 \u4f46\u6211\u4eec\u6bcf\u4e2a\u4eba\u90fd\u4f1a\u4e0d\u7ecf\u610f\u95f4\u7559\u610f\u5230\u592a\u9633\u7684\u989c\u8272\uff0c\u90a3\u5c31\u662f\u9ec4\u8272\u6216\u8005\u8bf4\u6a59\u8272\u3002 \u4ece\u5929\u6587\u5b66\u89d2\u5ea6\u6765\u8bb2\uff0c\u592a\u9633\u662f\u4e00\u9897\u9ec4\u77ee\u661f\uff0c\u56e0\u6b64\u66f4\u504f\u5411\u9ec4\u8272\u3002 \u4f46\u5f88\u591a\u4eba\u53ef\u80fd\u4e0d\u77e5\u9053\uff0c\u592a\u9633\u5149\u5176\u5b9e\u662f\u767d\u8272\u7684\u3002\",\"dateLastCrawled\":\"2024-06-30T14:08:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=4890619555020860&mkt=zh-CN&setlang=en-US&w=zCJY62V1lPuv_wQTdXL1AMw2YJH0dgrj\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 1, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.2\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u6709\u4e0d\u540c\u7684\u989c\u8272 - \u4e2d\u56fd\u6c14\u8c61\u5c40\u653f\u5e9c\u95e8\u6237\u7f51\u7ad9\",\"url\":\"https://www.cma.gov.cn/kppd/kppdqxwq/kppdjckp/202111/t20211103_4162011.html\",\"displayUrl\":\"https://www.cma.gov.cn/kppd/kppdqxwq/kppdjckp/202111/t...\",\"snippet\":\"\u5929\u7a7a\u662f\u84dd\u8272\u7684\uff0c\u662f\u592a\u9633\u5149\u7ebf\u5c04\u5165\u5927\u6c14\u5c42\u540e\uff0c\u9047\u5230\u5927\u6c14\u5206\u5b50\u548c\u60ac\u6d6e\u5728\u5927\u6c14\u4e2d\u7684\u5fae\u7c92\u53d1\u751f\u6563\u5c04\u7684\u7ed3\u679c\u3002 \u592a\u9633\u5149\u5728\u8fdb\u5165\u5927\u6c14\u5c42\u4f20\u64ad\u65f6\uff0c\u5927\u6c14\u5206\u5b50\u548c\u60ac\u6d6e\u7684\u5fae\u7c92\u80fd\u628a\u592a\u9633\u5149\u5411\u56db\u9762\u516b\u65b9\u6563\u5c04\u51fa\u53bb\uff0c\u6240\u4ee5\u5b83\u4eec\u5c31\u6210\u4e86\u6563\u5c04\u5149\u7684\u5149\u6e90\u3002 \u592a\u9633\u53ef\u89c1\u5149\u662f\u7531\u7ea2\u3001\u6a59\u3001\u9ec4\u3001\u7eff\u3001\u9752\u3001\u84dd\u3001\u7d2b\u7ec4\u6210\u7684\u3002 \u4e0d\u540c\u8272\u7684\u5149\u6ce2\u957f\u4e0d\u540c\uff0c\u6ce2\u957f\u8f83\u77ed\u7684\u7d2b\u3001\u84dd\u3001\u9752\u8272\u5149\u6ce2\u6700\u5bb9\u6613\u88ab\u6563\u5c04\uff0c\u800c\u6ce2\u957f\u8f83\u957f\u7684\u7ea2\u3001\u6a59\u3001\u9ec4\u8272\u5149\u7684\u900f\u5c04\u80fd\u529b\u8f83\u5f3a\uff0c\u5b83\u4eec\u80fd\u900f\u8fc7\u5927\u6c14\u5206\u5b50\u548c\u5fae\u7c92\uff0c\u4fdd\u6301\u539f\u6765\u7684\u65b9\u5411\u524d\u8fdb\uff0c\u5f88\u5c11\u88ab\u7a7a\u6c14\u5206\u5b50\u6563\u5c04\u3002 \u5bf9\u4e0b\u5c42\u7a7a\u6c14\u5206\u5b50\u6563\u5c04\u6765\u8bb2\uff0c\u4e3b\u8981\u662f\u84dd\u8272\u5149\u7ebf\u88ab\u6563\u5c04\u51fa\u6765\u3002 \u6240\u4ee5\uff0c\u4eba\u4eec\u770b\u5230\u7684\u5929\u7a7a\u662f\u851a\u84dd\u8272\u7684\u3002 \u4f4e\u5c42\u5927\u6c14\u4e2d\u6240\u89c1\u5230\u7684\u84dd\u8272\u5929\u7a7a\u4e5f\u4e0d\u662f\u4e00\u6210\u4e0d\u53d8\u7684\u3002 \u6709\u8f7b\u96fe\u65f6\uff0c\u770b\u5230\u7684\u5929\u7a7a\u662f\u767d\u8272\u7684\uff1b\u6709\u973e\u65f6\uff0c\u770b\u5230\u7684\u5929\u7a7a\u662f\u6de1\u84dd\u8272\u7684\u3002\",\"dateLastCrawled\":\"2024-06-29T17:31:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=4888815674019519&mkt=zh-CN&setlang=en-US&w=F2epRHJOO1SvLVAQA8Ew3iKNY3NWDDL9\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 2, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.3\",\"name\":\"\u5929\u7a7a\u4e3a\u4f55\u84dd\u8272\uff1f\u89e3\u6790\u84dd\u5149\u6ce2\u66f4\u5bb9\u6613\u6563\u5c04\u7684\u79d1\u5b66\u73b0\u8c61 - \u7b80\u4e66\",\"url\":\"https://www.jianshu.com/p/6a391ff8adc2\",\"displayUrl\":\"https://www.jianshu.com/p/6a391ff8adc2\",\"snippet\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u5448\u73b0\u84dd\u8272\u662f\u7531\u4e8e\u5927\u6c14\u4e2d\u7684\u6c14\u4f53\u548c\u5fae\u7c92\u5bf9\u592a\u9633\u5149\u7684\u6563\u5c04\u73b0\u8c61\u3002 \u592a\u9633\u5149\u662f\u7531\u5404\u79cd\u6ce2\u957f\u7684\u5149\u7ec4\u6210\u7684\uff0c\u5176\u4e2d\u5305\u62ec\u7ea2\u3001\u6a59\u3001\u9ec4\u3001\u7eff\u3001\u84dd\u548c\u7d2b\u8272\u7b49\u3002 \u5f53\u592a\u9633\u5149\u5c04\u5411\u5730\u7403\u7684\u5927\u6c14\u5c42\u65f6\uff0c\u5176\u4e2d\u7684\u84dd\u5149\u6ce2\u957f\u76f8\u5bf9\u8f83\u77ed\uff0c\u800c\u84dd\u5149\u6ce2\u957f\u7684\u5149\u5728\u5927\u6c14\u4e2d\u7684\u5206\u5b50\u548c\u5fae\u7c92\u4e2d\u53d1\u751f\u6563\u5c04\u7684\u51e0\u7387\u66f4\u9ad8\u3002 \u8fd9\u662f\u56e0\u4e3a\u84dd\u5149\u7684\u6ce2\u957f\u4e0e\u5927\u6c14\u4e2d\u7684\u5206\u5b50\u548c\u5fae\u7c92\u7684\u5c3a\u5bf8\u76f8\u8fd1\uff0c\u6240\u4ee5\u5b83\u4eec\u66f4\u5bb9\u6613\u4e0e\u84dd\u5149\u6ce2\u957f\u8fdb\u884c\u76f8\u4e92\u4f5c\u7528\u3002 \u5f53\u592a\u9633\u5149\u8fdb\u5165\u5927\u6c14\u5c42\u540e\uff0c\u5b83\u4f1a\u4e0e\u5927\u6c14\u4e2d\u7684\u6c14\u4f53\u5206\u5b50\uff08\u5982\u6c2e\u6c14\u548c\u6c27\u6c14\uff09\u4ee5\u53ca\u60ac\u6d6e\u5728\u7a7a\u6c14\u4e2d\u7684\u5fae\u5c0f\u7c92\u5b50\uff08\u5982\u6c34\u6ef4\u3001\u5c18\u57c3\u7b49\uff09\u53d1\u751f\u78b0\u649e\u3002 \u8fd9\u4e9b\u78b0\u649e\u4f1a\u4f7f\u84dd\u5149\u6ce2\u957f\u7684\u5149\u6563\u5c04\u5230\u5404\u4e2a\u65b9\u5411\uff0c\u5305\u62ec\u5411\u4e0a\u3001\u5411\u4e0b\u548c\u6c34\u5e73\u65b9\u5411\u3002 \u800c\u5176\u4ed6\u6ce2\u957f\u7684\u5149\uff0c\u5982\u7ea2\u5149\uff0c\u7531\u4e8e\u5176\u6ce2\u957f\u8f83\u957f\uff0c\u4e0e\u6c14\u4f53\u5206\u5b50\u548c\u5fae\u7c92\u7684\u76f8\u4e92\u4f5c\u7528\u8f83\u5c0f\uff0c\u6240\u4ee5\u76f8\u5bf9\u8f83\u5c11\u53d1\u751f\u6563\u5c04\u3002 \u7531\u4e8e\u84dd\u5149\u6ce2\u957f\u7684\u5149\u5728\u5927\u6c14\u4e2d\u66f4\u5bb9\u6613\u6563\u5c04\uff0c\u6240\u4ee5\u6211\u4eec\u5728\u89c2\u5bdf\u5929\u7a7a\u65f6\u4f1a\u770b\u5230\u84dd\u8272\u3002\",\"dateLastCrawled\":\"2024-06-05T17:51:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=4813537775147869&mkt=zh-CN&setlang=en-US&w=OAEfWpT2Y2qM8aL4zt09RT22aYcIH4fc\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 3, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.4\",\"name\":\"\u6839\u636e\u79d1\u5b66\uff1a\u4e3a\u4ec0\u4e48\u5929\u7a7a\u662f\u84dd\u8272\u7684\uff1f - sina\",\"url\":\"https://k.sina.cn/article_2215881863_8413ac87001001faw.html\",\"displayUrl\":\"https://k.sina.cn/article_2215881863_8413ac87001001faw.html\",\"snippet\":\"\u672c\u6587\u4ecb\u7ecd\u4e86\u592a\u9633\u53d1\u51fa\u7684\u4e0d\u540c\u6ce2\u957f\u7684\u5149\uff0c\u5730\u7403\u5927\u6c14\u5c42\u7684\u745e\u5229\u6563\u5c04\u7279\u6027\uff0c\u4ee5\u53ca\u4eba\u7c7b\u773c\u775b\u7684\u611f\u53d7\u8303\u56f4\uff0c\u8fd9\u4e09\u4e2a\u56e0\u7d20\u7ec4\u5408\u5728\u4e00\u8d77\u5bfc\u81f4\u5929\u7a7a\u7684\u84dd\u8272\u3002\u6587\u7ae0\u8fd8\u89e3\u91ca\u4e86\u65e5\u51fa\u548c\u65e5\u843d\u65f6\u5929\u7a7a\u7684\u4e0d\u540c\u989c\u8272\uff0c\u4ee5\u53ca\u592a\u9633\u5149\u7684\u5149\u8c31\u548c\u6563\u5c04\u73b0\u8c61\u3002\",\"dateLastCrawled\":\"2024-06-30T02:07:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=4723940458705024&mkt=zh-CN&setlang=en-US&w=EcjDocUL48JkMzIFRgW-3tYoj-Gw8Cun\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 4, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.5\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f-\u5927\u8fde\u7406\u5de5\u5927\u5b66\u5927\u5b66\u7269\u7406\u6559\u5b66\u4e2d\u5fc3\",\"url\":\"http://phyedu.dlut.edu.cn/info/1191/2212.htm\",\"displayUrl\":\"phyedu.dlut.edu.cn/info/1191/2212.htm\",\"snippet\":\"\u672c\u6587\u4ecb\u7ecd\u4e86\u745e\u5229\u6563\u5c04\u7684\u6982\u5ff5\u548c\u539f\u7406\uff0c\u4ee5\u53ca\u5b83\u5982\u4f55\u89e3\u91ca\u5929\u7a7a\u7684\u84dd\u8272\u548c\u65e5\u51fa\u65e5\u843d\u7684\u7ea2\u8272\u3002\u6587\u7ae0\u8fd8\u63d0\u4f9b\u4e86\u4e00\u4e9b\u76f8\u5173\u7684\u7269\u7406\u77e5\u8bc6\u548c\u79d1\u666e\u95ee\u9898\uff0c\u9002\u5408\u5bf9\u5149\u5b66\u611f\u5174\u8da3\u7684\u8bfb\u8005\u3002\",\"dateLastCrawled\":\"2024-06-28T19:23:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=4525375531672187&mkt=zh-CN&setlang=en-US&w=YJ2vdo91OcYJ52h0Lft7CFURnZYW1a9c\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 5, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.6\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f\u674e\u6c38\u4e50\u8001\u5e08\u7b2c\u4e00\u4e2a\u79d1\u666e\u89c6\u9891 - \u54d4\u54e9\u54d4\u54e9\",\"url\":\"https://www.bilibili.com/video/BV1cJ411W75a/\",\"displayUrl\":\"https://www.bilibili.com/video/BV1cJ411W75a\",\"snippet\":\"\u4eca\u5929\u6211\u4eec\u6765\u8ba8\u8bba\u4e00\u4e2a\u95ee\u9898\uff0c\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f \u65e9\u6668\u7684\u592a\u9633\u4e3a\u4ec0\u4e48\u662f\u7ea2\u8272\u7684\uff0c\u4e2d\u5348\u592a\u9633\u53c8\u53d8\u767d\u4e86\u3002 \u8fd9\u4e2a\u95ee\u9898\u53ef\u80fd\u5927\u5bb6\u5c0f\u7684\u65f6\u5019\u90fd\u95ee\u8fc7\u7238\u7238\u5988\u5988\uff0c\u4f46\u662f\u53ef\u80fd\u4e5f\u6ca1\u6709\u5f97\u5230\u5f88\u597d\u7684\u56de\u7b54\u3002 \u6211\u8bb0\u5f97\u6709\u4e00\u6b21\u770b\u300a\u5929\u5929\u5411\u4e0a\u300b\u8fd9\u4e2a\u680f\u76ee\uff0c\u6c6a\u6db5\u66fe\u7ecf\u8bf4\u8fc7\u4e00\u4e2a\u4e8b\u513f\u3002 \u4ed6\u8bf4\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u7684\u5462\uff1f \u56e0\u4e3a\u6d77\u662f\u84dd\u7684\uff0c\u90a3\u4e3a\u4ec0\u4e48\u6d77\u662f\u84dd\u7684\u5462\uff1f \u56e0\u4e3a\u6d77\u91cc\u6709\u9c7c\uff0c\u9c7c\u4f1a\u5410\u6ce1\u6ce1 \u535f\u565c \u535f\u565c...\u5c31\u628a\u8fd9\u4e2a\u6d77\u6c34\u5f04\u84dd\u4e86\u5f53\u7136\u4e86\u8fd9\u662f\u4e2a\u7b11\u8bdd\uff0c\u4ece\u79d1\u5b66\u7684\u89d2\u5ea6\u600e\u4e48\u89e3\u91ca\u8fd9\u4ef6\u4e8b\u513f\u5462\uff1f\u5185\u5bb9\u8be6\u89c1\u89c6\u9891\u2026\u2026, \u89c6\u9891\u64ad\u653e\u91cf 382349\u3001\u5f39\u5e55\u91cf 1402\u3001\u70b9\u8d5e\u6570 16054\u3001\u6295\u786c\u5e01\u679a\u6570 3689\u3001\u6536\u85cf\u4eba\u6570 3466\u3001\u8f6c\u53d1\u4eba\u6570 1867, \u89c6\u9891\u4f5c\u8005 \u674e\u6c38\u4e50\u8001\u5e08\u5b98\u65b9, \u4f5c\u8005\u7b80\u4ecb \u5fae\u4fe1\u516c\u4f17\u53f7\u201c\u674e\u6c38\u4e50\u8001\u5e08\u201d\uff0c\u76f8\u5173\u89c6\u9891\uff1a\u3010\u8da3\u5473\u5730\u7406\u3011\u5929\u7a7a\u989c\u8272\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f\",\"dateLastCrawled\":\"2024-06-26T15:19:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=5049241280459840&mkt=zh-CN&setlang=en-US&w=f-b4BNURRCb4IWeoQbJBUvAbK66hdeeU\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 6, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{\"id\":\"https://api.bing.microsoft.com/api/v7/#WebPages.7\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u7684\uff1f\u80cc\u540e\u9690\u85cf\u7740\u4ec0\u4e48\u5316\u5b66\u539f\u7406\uff1f_\u4e01\u8fbe\u5c14_\u84dd\u8272 ...\",\"url\":\"https://www.sohu.com/a/593912270_121124329\",\"displayUrl\":\"https://www.sohu.com/a/593912270_121124329\",\"snippet\":\"\u5982\u679c\u6982\u62ec\u6765\u8bb2\uff0c\u5c31\u662f\u4e01\u8fbe\u5c14\u6548\u5e94\u89e3\u91ca\u201c\u5929\u7a7a\u4e3a\u4f55\u662f\u84dd\u8272\u201d\uff0c\u5b83\u7684\u7ed3\u8bba\u5e94\u8be5\u4e3a\uff1a\u4e0d\u540c\u5730\u533a\u7531\u4e8e\u73af\u5883\u4e0d\u4e00\u6837\uff0c\u56e0\u6b64\u5929\u7a7a\u7684\u989c\u8272\u5dee\u5f02\u4f1a\u5f88\u660e\u663e\u3002 \u4f46\u5b9e\u9645\u4e0a\uff0c\u8fd9\u4e00\u70b9\u5e76\u4e0d\u5b58\u5728\uff0c\u90a3\u4e48\u5929\u7a7a\u5230\u5e95\u4e3a\u4ec0\u4e48\u5448\u73b0\u84dd\u8272\u5462\uff1f \u73b0\u5728\u6211\u4eec\u5df2\u7ecf\u80fd\u628a\u5927\u6c14\u4e2d\u7684\u6742\u8d28\u5c0f\u5fae\u7c92\u7684\u5f71\u54cd\u6392\u9664\u4e86\uff08\u81f3\u5c11\u4e0d\u662f\u4e3b\u8981\u539f\u56e0\uff09\uff0c\u90a3\u4e48\u8fd8\u6709\u4ec0\u4e48\u5462\uff1f \u601d\u6765\u60f3\u53bb\uff0c\u4f3c\u4e4e\u5c31\u53ea\u6709\u5927\u6c14\u672c\u8eab\u4e86\uff0c\u96be\u9053\u662f\u56e0\u4e3a\u5927\u6c14\u4e2d\u7684\u5404\u79cd\u6c14\u4f53\u5206\u5b50\u5417\uff1f \u5f88\u5e78\u8fd0\uff0c\u6211\u4eec\u7684\u60f3\u6cd5\u548c\u8457\u540d\u7269\u7406\u5b66\u5bb6 \u7ea6\u7ff0\u00b7\u5a01\u5ec9\u00b7\u65af\u7279\u62c9\u7279\u8d70\u5230\u4e00\u5757\uff08\u4e5f\u5c31\u662f\u745e\u5229\u7537\u7235\uff0c\u56e0\u6b64\u540e\u4eba\u76f4\u63a5\u79f0\u5176\u4e3a \u745e\u5229\uff0c\u8fd9\u79cd\u53eb\u6cd5\u4e5f\u4f53\u73b0\u5728\u7269\u7406\u5b66\u5bb6\u5f00\u5c14\u6587\u8eab\u4e0a\uff0c\u5b9e\u9645\u4e0a\u4ed6\u7684\u672c\u540d\u53eb\u505a\u5a01\u5ec9\u00b7\u6c64\u59c6\u900a\uff09 \u5728\u7ecf\u8fc7\u4ed4\u7ec6\u7814\u7a76\u540e\uff0c\u745e\u5229\u53d1\u73b0\uff0c\u6563\u5c04\u73b0\u8c61\u4e0d\u4ec5\u4ec5\u4f1a\u53d1\u751f\u5728\u6742\u8d28\u5fae\u7c92\u8eab\u4e0a\uff0c\u5bf9\u4e8e\u5355\u72ec\u7684\u539f\u5b50\u6216\u5206\u5b50\u800c\u8a00\uff0c\u6563\u5c04\u73b0\u8c61\u540c\u6837\u4f1a\u53d1\u3002\",\"dateLastCrawled\":\"2024-06-25T12:04:00Z\",\"cachedPageUrl\":\"http://cncc.bingj.com/cache.aspx?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&d=4764549377556752&mkt=zh-CN&setlang=en-US&w=xOe2-oCwnSp2qocCdsGpYYRrLvi5299U\",\"language\":\"zh_chs\",\"isFamilyFriendly\":true,\"isNavigational\":false}"}, "index": 7, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "webpage", "content": "{}"}, "index": 8, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": true}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=678CDEA1B1B8BB1EB57466421C23E9AE8EE70039&FORM=IQFRBA\",\"name\":\"\u4e3a\u4ec0\u4e48\u5929\u7a7a\u662f\u84dd\u8272\u7684\u539f\u7406\uff08\u5730\u7403\u5927\u6c14\u5c42\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\uff0c\u84dd\u5929\u662f\u5982\u4f55\u5f62\u6210\u7684\uff1f\uff09 | \u8bf4\u660e\u4e66\u7f51\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.9f9RwmII52Po_WqIC6lZegHaEo&pid=Api\",\"datePublished\":\"2022-10-27T06:52:00Z\",\"contentUrl\":\"https://www.shuomingshu.cn/wp-content/uploads/images/2022/10/27/d1525a40f3714fa19b860b65b807d0ff_2ioofc53dak.jpg\",\"hostPageUrl\":\"https://www.shuomingshu.cn/changshi/159108.html\",\"contentSize\":\"316482 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://www.shuomingshu.cn/changshi/159108.html\",\"width\":1920,\"height\":1200,\"thumbnail\":{\"height\":296,\"width\":474}}"}, "index": 0, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=7B06D7B8BF109A498CE189B2A50F475F80DBB0D6&FORM=IQFRBA\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f\u745e\u5229\u6563\u5c04\u7684\u7ed3\u679c\uff01 - \u597d\u6c49\u79d1\u666e\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.Bkhxj8h-JfBt15G2i4tldQHaEK&pid=Api\",\"datePublished\":\"2022-06-13T08:58:00Z\",\"contentUrl\":\"https://www.108hei.com/wp-content/uploads/2022/06/2022060600184929.jpg\",\"hostPageUrl\":\"https://www.108hei.com/archives/4750\",\"contentSize\":\"72103 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://www.108hei.com/archives/4750\",\"width\":800,\"height\":450,\"thumbnail\":{\"height\":266,\"width\":474}}"}, "index": 1, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=15186B35B9C89DC9CF17FE9015378A310F7AB645&FORM=IQFRBA\",\"name\":\"\u84dd\u8272\u5929\u7a7a\u56fe\u7247-\u7f8e\u4e3d\u7684\u84dd\u8272\u5929\u7a7a\u666f\u8272\u7d20\u6750-\u9ad8\u6e05\u56fe\u7247-\u6444\u5f71\u7167\u7247-\u5bfb\u56fe\u514d\u8d39\u6253\u5305\u4e0b\u8f7d\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.-QUXZU1hCl3WNyHgvPfOawHaE7&pid=Api\",\"datePublished\":\"2018-11-23T22:50:00Z\",\"contentUrl\":\"http://pic.52112.com/JPG-180505/180505_34/hvuvO9Mc2X_small.jpg\",\"hostPageUrl\":\"http://www.52112.com/pic/166521.html\",\"contentSize\":\"42430 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"http://www.52112.com/pic/166521.html\",\"width\":800,\"height\":533,\"thumbnail\":{\"height\":315,\"width\":474}}"}, "index": 2, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=30B5A35384A9BB3B0A00EC06CF6E44F92E1DE1F6&FORM=IQFRBA\",\"name\":\"\u84dd\u8272\u5929\u7a7a\u56fe\u7247-\u7f8e\u4e3d\u7684\u84dd\u8272\u5929\u7a7a\u666f\u8272\u7d20\u6750-\u9ad8\u6e05\u56fe\u7247-\u6444\u5f71\u7167\u7247-\u5bfb\u56fe\u514d\u8d39\u6253\u5305\u4e0b\u8f7d\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.fTKHCD_C7DwS3yE_aIJN2QHaE6&pid=Api\",\"datePublished\":\"2019-11-09T03:30:00Z\",\"contentUrl\":\"https://pic.52112.com/JPG-180515/180515_65/WhdZr2DmEb_small.jpg\",\"hostPageUrl\":\"https://www.52112.com/pic/166521.html\",\"contentSize\":\"34242 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://www.52112.com/pic/166521.html\",\"width\":800,\"height\":530,\"thumbnail\":{\"height\":314,\"width\":474}}"}, "index": 3, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=678CDEA1B1B8BB1EB57457E907C5124EC1DD4905&FORM=IQFRBA\",\"name\":\"\u4e3a\u4ec0\u4e48\u5929\u7a7a\u662f\u84dd\u8272\u7684\u539f\u7406\uff08\u5730\u7403\u5927\u6c14\u5c42\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\uff0c\u84dd\u5929\u662f\u5982\u4f55\u5f62\u6210\u7684\uff1f\uff09 | \u8bf4\u660e\u4e66\u7f51\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.d0wNadoC9qJrJmrJcCRwKAHaEo&pid=Api\",\"datePublished\":\"2022-10-27T06:52:00Z\",\"contentUrl\":\"https://www.shuomingshu.cn/wp-content/uploads/images/2022/10/27/416288d7299b4c9798306dc3f1867c31_lijwoe1a5ju.jpg\",\"hostPageUrl\":\"https://www.shuomingshu.cn/changshi/159108.html\",\"contentSize\":\"717386 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://www.shuomingshu.cn/changshi/159108.html\",\"width\":1920,\"height\":1200,\"thumbnail\":{\"height\":296,\"width\":474}}"}, "index": 4, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=087013AF1837B1C5B62B413D3B40235CDC17384E&FORM=IQFRBA\",\"name\":\"\u79d1\u5b66\u63a2\u7d22|\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684 - \u77e5\u4e4e\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.97dMLpFuXDktvMqMCQXDpAHaJ4&pid=Api\",\"datePublished\":\"2022-05-27T11:20:00Z\",\"contentUrl\":\"https://pic3.zhimg.com/v2-12cee2c14a29f8b950b1e2d5d58fd262_r.jpg\",\"hostPageUrl\":\"https://zhuanlan.zhihu.com/p/497321098\",\"contentSize\":\"125626 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://zhuanlan.zhihu.com/p/497321098\",\"width\":900,\"height\":1200,\"thumbnail\":{\"height\":632,\"width\":474}}"}, "index": 5, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=3DEA3AC6114ED05494435A0928950CFE65A4F104&FORM=IQFRBA\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f\u4e03\u4e2a\u89d2\u5ea6\u5206\u6790\uff0c\u770b\u5b8c\u604d\u7136\u5927\u609f-\u641c\u72d0\u5927\u89c6\u91ce-\u641c\u72d0\u65b0\u95fb\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.IYNJhtfbhZN8e0xfK5sTgQHaD5&pid=Api\",\"datePublished\":\"2022-12-13T02:54:00Z\",\"contentUrl\":\"http://5b0988e595225.cdn.sohucs.com/images/20190909/4abdd2cccad14773b196924e17d4a454.png\",\"hostPageUrl\":\"https://www.sohu.com/picture/339707477\",\"contentSize\":\"551857 B\",\"encodingFormat\":\"png\",\"hostPageDisplayUrl\":\"https://www.sohu.com/picture/339707477\",\"width\":1251,\"height\":658,\"thumbnail\":{\"height\":249,\"width\":474}}"}, "index": 6, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=83F664F4584738613EE237F67E0F1EF7DC060FBE&FORM=IQFRBA\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff1f\u4f60\u53ef\u80fd\u4e0d\u77e5\u9053\u7684\u771f\u76f8 - \u77e5\u4e4e\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.FyeSHlRW_OAY_i1uALO2cQHaF7&pid=Api\",\"datePublished\":\"2023-07-10T07:17:00Z\",\"contentUrl\":\"https://pic2.zhimg.com/v2-7efb0c14a23bdf71d2a3cd8cfec074ed_b.jpg\",\"hostPageUrl\":\"https://zhuanlan.zhihu.com/p/642598707\",\"contentSize\":\"28540 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://zhuanlan.zhihu.com/p/642598707\",\"width\":720,\"height\":576,\"thumbnail\":{\"height\":379,\"width\":474}}"}, "index": 7, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "source", "content_type": "image", "content": "{\"webSearchUrl\":\"https://www.bing.com/images/search?q=%E5%A4%A9%E7%A9%BA%E4%B8%BA%E4%BB%80%E4%B9%88%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84&id=A38713E9B0912C68F7A0AE979DF3462FBB060DD4&FORM=IQFRBA\",\"name\":\"\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\u4ec0\u4e48\u539f\u7406(\u5929\u7a7a\u4e3a\u4ec0\u4e48\u662f\u84dd\u8272\u7684\uff0c\u539f\u6765\u662f\u8fd9\u6837\u5f62\u6210\u7684) | \u8bf4\u660e\u4e66\u7f51\",\"thumbnailUrl\":\"https://tse1-mm.cn.bing.net/th?id=OIP-C.O1HFqDe7FNnxX-rPmKdipgHaES&pid=Api\",\"datePublished\":\"2022-12-12T02:45:00Z\",\"contentUrl\":\"https://www.shuomingshu.cn/wp-content/uploads/images/2022/12/12/c0a9a32528814066894ef8a8097ccf28_1dtp20q5ry4.jpg\",\"hostPageUrl\":\"https://www.shuomingshu.cn/changshi/175090.html\",\"contentSize\":\"17781 B\",\"encodingFormat\":\"jpeg\",\"hostPageDisplayUrl\":\"https://www.shuomingshu.cn/changshi/175090.html\",\"width\":628,\"height\":364,\"thumbnail\":{\"height\":274,\"width\":474}}"}, "index": 8, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
···
data:{"event": "message", "message": {"role": "assistant", "type": "answer", "content_type": "text", "content": "\u4e4b\u6240\u4ee5\u5448\u73b0\u84dd\u8272"}, "index": 1, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "answer", "content_type": "text", "content": "\uff0c\u662f\u7531\u4e8e\u592a\u9633\u5149"}, "index": 2, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
data:{"event": "message", "message": {"role": "assistant", "type": "answer", "content_type": "text", "content": "\u5728\u8fdb\u5165\u5927\u6c14\u5c42"}, "index": 3, "conversation_id": "4cc9e91fded948328e82739390db9c36", "seq_id": 0, "is_finish": false}
···
data:{"event": "done"}
```

## 模态卡字段说明

### 通用参数

| **名称**      | **类型**        | **中文名**       | **说明**                                                     |
| ------------- | --------------- | ---------------- | ------------------------------------------------------------ |
| id            | string          |                  |                                                              |
| name          | string          | 网页标题         |                                                              |
| url           | string          | 网页Url          |                                                              |
| displayUrl    | string          | 网页显示Url      |                                                              |
| snippet       | string          | 文本摘要         |                                                              |
| summary       | string          | 总结摘要         |                                                              |
| siteName      | string          | 网站名称         |                                                              |
| siteIcon      | string          | 网站图标         |                                                              |
| datePublished | string          | 网页发布日期     |                                                              |
| **modelCard** | Object 或 Array | 模态卡结构化信息 | 2026年08月29日移除：根据模态卡类型不同，是 Object 或 Array（2） |

### 模态卡参数_V2

### 示例

```json
{
      "role": "assistant",
      "type": "source",
      "content_type": "weather_china_v2",
      "content": "[{\"id\":null,\"name\":\"北京天气预报_一周天气预报\",\"url\":\"https://www.weatherol.com.cn/home?id=101010100\",\"displayUrl\":\"https://www.weatherol.com.cn/home?id=101010100\",\"snippet\":\"# 天气预报：北京天气预报_一周天气预报\\n# 天气跳转地址：https://h5.weatherol.com.cn/tqhome.html?cityid=110000\\n# 天气预报实况转跳地址：htt\",\"summary\":\"# 天气预报：北京天气预报_一周天气预报\\n# 天气跳转地址：https://h5.weatherol.com.cn/tqhome.html?cityid=110000\\n# 天气预报实况转跳地址：https://h5.weatherol.com.cn/tqhappeing.html?cityid=110000\\n# 预警跳转地址：https://h5.weatherol.com.cn/tqalert.html?cityid=110000\\n# 分钟降水跳转地址：https://h5.weatherol.com.cn/tqrainfall.html?cityid=110000\\n# 台风预报跳转地址：https://h5.weatherol.com.cn/tqtyphoon.html?cityid=110000\\n# 更新时间：北京时间13日10:15\\n# 城市：北京\\n# 日级天气预报：\\n\\n日期：2026-08-12\\n星期：周三\\n最高温度（摄氏度）：26\\n最低温度（摄氏度）：22\\n白天天气状态：大雨\\n夜间天气状态：雷阵雨\\n当天天气状态：大雨转雷阵雨\\n白天风向：东北风\\n夜间风向：北风\\n当天风向：东北风\\n白天风级：微风\\n夜间风级：微风\\n当天风级：微风\\n尾号限行：3和8\\n湿度：91\\n日出时间：05:23\\n日落时间：19:16\\n\\n日期：2026-08-13\\n星期：周四\\n最高温度（摄氏度）：29\\n最低温度（摄氏度）：22\\n体感温度（摄氏度）：27\\n白天天气状态：多云\\n夜间天气状态：多云\\n当天天气状态：多云\\n白天风向：东风\\n夜间风向：北风\\n当天风向：东风\\n白天风级：微风\\n夜间风级：微风\\n当天风级：微风\\n尾号限行：4和9\\n湿度：77\\n日出时间：05:24\\n日落时间：19:15\\n空气质量：32\\n\\n日期：2026-08-14\\n星期：周五\\n最高温度（摄氏度）：31\\n最低温度（摄氏度）：23\\n白天天气状态：\",\"siteName\":\"气象在线\",\"siteIcon\":\"https://th.bochaai.com/favicon?domain_url=https://www.weatherol.com.cn/home?id=101010100\",\"datePublished\":\"2026-08-13T10:26:42+08:00\"}]"
}
```

### 模态卡参数_V1（已下线）

### 天气

**国内天气**

- **weather_china**：国内天气，示例搜索词：北京天气、杭州天气

**国际天气**

- **weather_international**：国际天气，示例搜索词：巴黎天气

### 百科

**百科专业版**

- **baike_pro:** 百科专业版，示例搜索词：西瓜的功效与作用

### 医疗

**医疗普通版**

- **medical_common**：医疗普通版，示例搜索词：站着和坐着哪个对腰椎伤害大

**医疗专业版**

- **medical_pro**：医疗专业版，示例搜索词：站着和坐着哪个对腰椎伤害大

### 万年历

- **calendar**：万年历，示例搜索词：万年历

### 火车

**火车线路**

- **train_line**：火车线路、车票信息，示例搜索词：长春到白城火车时刻表

**火车站点信息、列车时刻表**

- **train_station_common：火车站点信息、列车时刻表，示例搜索词：K84次列车途经站点**

**火车站点信息、列车时刻表专业版**

- **train_station_pro**：火车站点信息、列车时刻表专业版，示例搜索词：G2556高铁时刻表停靠站

### 星座属相

**中国属相**

- **star_chinese_zodiac_animal**：中国属相、生肖运势，示例搜索词：
  - 属虎男最佳婚配属相
  - 属马人性格好吗

**中国属相年份**

- **star_chinese_zodiac**：中国属相年份，示例搜索词：
  - 2024年是什么年
  - 94年属什么的

**星座**

- **star_western_zodiac_sign**：星座，示例搜索词：
  - 水瓶座
  - 射手座性格

**星座日期**

- **star_western_zodiac**：星座日期，示例搜索词：
  - 12月是什么星座
  - 8月份星座

### 贵金属

**价格**

- **gold_price**：贵金属价格，示例搜索词：
  - 今日金价
  - 现在黄金多少钱一克

**价格趋势**

- **gold_price_trend**：贵金属价格趋势，示例搜索词：黄金今日价格

**期货价格趋势**

- **gold_price_futures_trend**：贵金属期货价格趋势，示例搜索词：黄金期货实时行情

### 汇率

- **exchangerate**：汇率，示例搜索词：
  - 美元对人民币汇率
  - 一美元等于多少人民币

### 油价

- **oil_price**：油价，示例搜索词：
  - 今日油价
  - 北京今日油价92汽油

### 手机

- **phone**：手机参数、参数对比，示例搜索词：华为pura70和mate60哪个好

### 股票

- **stock**：股票，示例搜索词：东方财富股票

### 汽车

**汽车普通版**

- **car_common**：汽车信息，示例搜索词：长安汽车

**汽车专业版**

- **car_pro**：汽车信息专业版，示例搜索词：宝马x3

## Python SDK

### 源码

```python
# BoCha AI Search Python SDK
import requests, json
from typing import Iterator

def bocha_ai_search(
    query: str,
    api_key: str,
    api_url: str = "https://api.bocha.cn/v1/ai-search",
    freshness: str = "noLimit",
    answer: bool = False,
    stream: bool = False
):
    """ 博查搜索 """
    data = {
        "query": query,
        "freshness": freshness,
        "answer": answer,
        "stream": stream
    }

    resp = requests.post(
        api_url,
        headers={"Authorization": f"Bearer {api_key}"},
        json=data,
        stream=stream
    )

    if stream:
        return (json.loads(line) for line in parse_response_stream(resp.iter_lines()))
    else:
        if resp.status_code == 200:
            return resp.json()
        else:
            # requests.Response 使用 status_code 表示 HTTP 状态码，避免错误分支再次触发属性异常。
            return { "code": resp.status_code, "msg": "bocha ai search api error." }

def parse_response_stream(resp: Iterator[bytes]) -> Iterator[str]:
    """将stream的sse event bytes数据解析成line格式"""
    for line in resp:
        if line:
            if line.startswith(b"data:"):
                _line = line[len(b"data:"):]
                _line = _line.decode("utf-8")
            else:
                _line = line.decode("utf-8")
            yield _line
```

### 用法 - 非流式输出

```python
BOCHA_API_KEY = "YOUR-API-KEY"
BOCHA_API_URL = "https://api.bocha.cn/v1/ai-search"

response = bocha_ai_search(
    api_url=BOCHA_API_URL,
    api_key=BOCHA_API_KEY,
    query="天空为什么是蓝色的",
    freshness="noLimit",
    answer=False,
    stream=False
)

print(json.dumps(response))
```

### 用法 - SSE 流式输出

```python
BOCHA_API_KEY = "YOUR-API-KEY"
BOCHA_API_URL = "https://api.bocha.cn/v1/ai-search"

resps = bocha_ai_search(
    api_url=BOCHA_API_URL,
    api_key=BOCHA_API_KEY,
    query="天空为什么是蓝色的",
    freshness="noLimit",
    answer=True,
    stream=True
)

for resp in resps:
    print(resp)
    # if resp.get('event', "") == 'message':
    #     if resp.get('message', {}).get('type', "") == 'answer':
    #         print(resp.get('message', {}).get('content', ""))
    #     if resp.get('message', {}).get('content_type', "") == 'douyin':
    #         print(resp.get('message', {}).get('content', ""))
    # if resp.get('event', "") == 'done':
    #     print('完成了')
    # if resp.get('code', ""):
    #     print(resp.get('msg'))
    # if resp.get('event', "") == 'message':
    #     print(resp.get('message', {}).get('content', ""))
    # if resp.get('event', "") == 'done':
    #     print('完成了')
    # if resp.get('code', ""):
    #     print(resp.get('msg'))
```
