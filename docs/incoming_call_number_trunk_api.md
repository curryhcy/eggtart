# 来电回调中继号查询接口文档

## 1. 接口信息

- 接口名称: 按 mainId 查询来电回调中继号
- 请求方法: GET
- 接口路径: /api/v1/inComingCallBack/numberTrunk
- 鉴权要求: 无需登录（开放接口）
- Content-Type: application/json

## 2. 请求参数

| 参数名 | 位置 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| mainId | query | string | 是 | 主通话ID，对应 t_incoming_call_callback_raw.main_unique_id |

### 请求示例

```bash
curl -G 'http://eggtart.tianjinzhaofa.cn/api/v1/inComingCallBack/numberTrunk' \
  --data-urlencode 'mainId=medias_2-1774406775.27698'
```

## 3. 响应说明

统一响应结构:

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

### 3.1 查询成功（命中数据）

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "mainId": "medias_2-1774406775.27698",
    "numberTrunk": "02168628999"
  }
}
```

### 3.2 查询成功（未命中数据）

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

### 3.3 参数错误（mainId 为空）

```json
{
  "code": 400,
  "message": "mainId 不能为空"
}
```

### 3.4 服务异常

```json
{
  "code": 500,
  "message": "查询 numberTrunk 失败"
}
```

## 4. 查询逻辑说明

- 按 mainId 匹配 t_incoming_call_callback_raw.main_unique_id。
- 使用最新一条记录（按 id 倒序）作为返回结果。
- 返回字段为该条记录的 number_trunk。

## 5. 备注

- 本接口用于来电回调链路中根据主通话ID反查中继号码。
- 如果同一个 mainId 存在多条回调数据，以最后入库的一条为准。
