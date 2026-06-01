# LLM 分析结果接收接口文档

## 1. 接口信息

- 接口名称: LLM 分析结果接收
- 请求方法: POST
- 接口路径: `https://eggtart-api.tianjinzhaofa.cn/api/v1/llm_analysis`
- 鉴权要求: 无需登录（开放接口）
- Content-Type: `application/json`

## 2. 请求参数

> 说明: 第三方传入的字段都有可能为空；接口不做必填校验，能解析 JSON 即会尝试落库。

| 参数名                 | 类型   | 必填 | 说明                                       |
| ---------------------- | ------ | ---- | ------------------------------------------ |
| cno                    | string | 否   | 座席号                                     |
| sentenceBeginTimestamp | int64  | 否   | 句子开始时间戳，毫秒                       |
| monitorSide            | int    | 否   | 监控方                                     |
| sentenceIndex          | int    | 否   | 句子序号，当前仅接收，不单独落库           |
| sentenceId             | string | 否   | 句子唯一ID，当前仅接收，不单独落库         |
| mainUniqueId           | string | 否   | 主通话ID                                   |
| finish                 | int    | 否   | 是否结束标记，当前仅接收，不单独落库       |
| enterpriseId           | int64  | 否   | 企业ID，当前仅接收，不单独落库             |
| text                   | string | 否   | 转写文本                                   |
| beginTime              | int    | 否   | 句子开始偏移，毫秒，当前仅接收，不单独落库 |
| endTime                | int    | 否   | 句子结束偏移，毫秒，当前仅接收，不单独落库 |
| sentenceType           | string | 否   | 句子类型，当前仅接收，不单独落库           |
| uniqueId               | string | 否   | 通话唯一ID，当前仅接收，不单独落库         |
| llm_result             | object | 否   | LLM 分析结果                               |
| llm_result.hit         | bool   | 否   | 是否命中；不传时默认为 false               |
| llm_result.category    | string | 否   | 命中分类                                   |
| llm_result.sub_type    | string | 否   | 具体子类型                                 |
| llm_result.reason      | string | 否   | 命中原因                                   |
| llm_result.extra       | object | 否   | 扩展字段，原样按 JSON 落库                 |

## 3. 请求示例

```bash
curl -X POST 'https://eggtart-ai.tianjinzhaofa.cn/api/v1/llm_analysis' \
  -H 'Content-Type: application/json' \
  -d '{
    "cno": "860123456789",
    "sentenceBeginTimestamp": 1747040000123,
    "monitorSide": 0,
    "sentenceIndex": 12,
    "sentenceId": "sentence_001",
    "mainUniqueId": "main_call_123456",
    "finish": 1,
    "enterpriseId": 10001,
    "text": "你好，我想咨询一下保单问题",
    "beginTime": 1200,
    "endTime": 5600,
    "sentenceType": "NORMAL",
    "uniqueId": "call_123456",
    "llm_result": {
      "hit": true,
      "category": "REFUND_REQUEST",
      "sub_type": "具体子类型",
      "reason": "用户明确表达想咨询退保或退款相关问题",
      "extra": {
        "source": "llm",
        "trace_id": "trace_001"
      }
    }
  }'
```

### 空值示例

```json
{
  "cno": "",
  "sentenceBeginTimestamp": 0,
  "monitorSide": 0,
  "mainUniqueId": "",
  "text": "",
  "llm_result": {
    "hit": false,
    "category": "",
    "sub_type": "",
    "reason": ""
  }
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
  "message": "解析 LLM 分析结果失败"
}
```

### 4.3 服务异常

```json
{
  "code": 500,
  "message": "处理 LLM 分析结果失败"
}
```

## 5. 落库说明

落库表: `t_llm_analysis_result`

| 请求字段               | 数据库字段               | 说明                     |
| ---------------------- | ------------------------ | ------------------------ |
| cno                    | cno                      | 座席号                   |
| sentenceBeginTimestamp | sentence_begin_timestamp | 句子开始时间戳           |
| monitorSide            | monitor_side             | 监控方                   |
| mainUniqueId           | main_unique_id           | 主通话ID，可为空         |
| text                   | text                     | 转写文本                 |
| llm_result.hit         | hit                      | 是否命中                 |
| llm_result.category    | category                 | 命中分类                 |
| llm_result.sub_type    | sub_type                 | 具体子类型               |
| llm_result.reason      | reason                   | 命中原因                 |
| llm_result.extra       | extra                    | 扩展字段 JSON            |
| 原始请求体             | raw_body                 | 完整 JSON 原文，便于排查 |
| 服务端生成             | created_at               | 创建时间                 |

## 6. 备注

- 仅要求请求体是合法 JSON；业务字段均允许为空。
- 如果 `llm_result` 未传，`hit` 按 false 落库，`category`、`sub_type` 和 `reason` 按空字符串落库。
- 建表 SQL 见 `docs/llm_analysis_result.sql`。

## 7. 前端命中结果保存接口

- 接口名称: LLM 分析命中结果保存
- 请求方法: POST
- 接口路径: `/api/v1/llm_analysis/hit`
- 鉴权要求: 需要登录
- Content-Type: `application/json`

请求体与 `/api/v1/llm_analysis` 基本保持一致，并额外支持 `recognizedCorrect` 字段。该接口用于前端按展示规则判断后，将需要展示的 LLM 分析结果保存到单独表。

额外请求字段:

| 参数名            | 类型 | 必填 | 说明                   |
| ----------------- | ---- | ---- | ---------------------- |
| recognizedCorrect | bool | 否   | 是否识别正确，默认是   |

成功响应:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

落库表: `t_llm_analysis_hit_result`

新增字段 `recognizedCorrect` 落库到 `recognized_correct`。

建表 SQL 见 `docs/llm_analysis_hit_result.sql`。
