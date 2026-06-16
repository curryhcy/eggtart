# 舆情文章数据接收接口文档

## 1. 接口信息

- 接口名称: 舆情文章数据接收
- 请求方法: POST
- 接口路径: `/api/v1/publicOpinion/article/receive`
- 鉴权要求: 无需登录（开放接口）
- Content-Type: `application/json`

## 2. 请求参数

> 说明: 所有字段都允许缺失、`null` 或空字符串，接口正常接收并按原值落库。

| 参数名 | 类型 | 必填 | 说明 | 示例 |
| --- | --- | --- | --- | --- |
| md5_doc_id | string | 否 | 文章ID | `9df72d1961bbda66d2488936a7d17051` |
| headline | string | 否 | 文章标题 | `小米17 Ultra徠卡版來了！準備了這份神秘的新年禮物，新的一年，愛一下老己。#小米17ultra` |
| content | string | 否 | 文章内容 | `期待期待` |
| pub_time | string | 否 | 发文时间 | `2025/12/25 8:24` |
| alert_summary | string | 否 | 摘要 | `` |
| source | string | 否 | 媒体名称 | `抖音 APP` |
| author | string | 否 | 作者名称 | `什麼我是混子` |
| doc_url | string | 否 | 文章链接 | `https://www.douyin.com/share/video/7587317652733873442` |
| profile_url | string | 否 | 作者主页链接 | `https://www.douyin.com/share/video/7587317652733873442` |
| subject_sentiment | string | 否 | 主体情感 | `中性` |
| keyword | string | 否 | 命中关键词 | `小米` |
| is_ocr | string | 否 | 是否含OCR | `TRUE` |
| ocr_content | string | 否 | OCR内容 | `期待期待` |
| region | string | 否 | 作者地区 | `北京` |
| push_time | string | 否 | 文章推送时间 | `2025/12/25 8:24` |
| fans_cnt | int | 否 | 粉丝数 | `0` |
| like_cnt | int | 否 | 点赞数 | `0` |
| reply_cnt | int | 否 | 评论数 | `0` |
| forward_cnt | int | 否 | 转发数 | `0` |
| share_cnt | int | 否 | 分享数 | `0` |
| collect_cnt | int | 否 | 收藏数 | `0` |
| view_cnt | int | 否 | 阅读数 | `5` |
| data_source | int | 否 | 数据来源 | `1` |

## 3. 请求示例

```bash
curl -X POST 'https://api.example.com/api/v1/publicOpinion/article/receive' \
  -H 'Content-Type: application/json' \
  -d '{
    "md5_doc_id": "9df72d1961bbda66d2488936a7d17051",
    "headline": "小米17 Ultra徠卡版來了！準備了這份神秘的新年禮物，新的一年，愛一下老己。#小米17ultra",
    "content": "期待期待",
    "pub_time": "2025/12/25 8:24",
    "alert_summary": "",
    "source": "抖音 APP",
    "author": "什麼我是混子",
    "doc_url": "https://www.douyin.com/share/video/7587317652733873442",
    "profile_url": "https://www.douyin.com/share/video/7587317652733873442",
    "subject_sentiment": "中性",
    "keyword": "小米",
    "is_ocr": "TRUE",
    "ocr_content": "期待期待",
    "region": "北京",
    "push_time": "2025/12/25 8:24",
    "fans_cnt": 0,
    "like_cnt": 0,
    "reply_cnt": 0,
    "forward_cnt": 0,
    "share_cnt": 0,
    "collect_cnt": 0,
    "view_cnt": 5,
    "data_source": 1
  }'
```

### 空值示例

```json
{
  "md5_doc_id": null,
  "headline": "",
  "content": null,
  "fans_cnt": 0,
  "data_source": null
}
```

## 4. 响应说明

统一响应结构:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

### 4.1 成功响应

```json
{
  "code": 200,
  "message": "success"
}
```

### 4.2 JSON 解析失败

```json
{
  "code": 400,
  "message": "请求参数格式错误"
}
```

### 4.3 服务异常

```json
{
  "code": 500,
  "message": "处理舆情文章数据失败"
}
```

## 5. 落库说明

- 落库表: `t_public_opinion_article`
- 建表语句: `docs/public_opinion_article.sql`
- 业务字段允许为空。
- `pub_time`、`push_time` 按字符串原样保存，不解析为时间类型。
- `is_ocr` 按字符串原样保存，不转换为 bool。
- 接口额外保存 `raw_body`，用于追溯第三方原始请求。
