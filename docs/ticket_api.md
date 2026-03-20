# 售后工单管理系统 API 接口文档

## 基础信息

- **Base URL**: `/api/v1`
- **Content-Type**: `application/json`
- **认证方式**: JWT Token

## 响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 一、工单管理接口

### 1. 创建工单

**接口地址**: `POST /ticket/create`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| businessType | string | 是 | 业务主体，如车险业务、健康险业务等 |
| source | int | 是 | 工单来源：1-一线升级 2-系统自动创建 3-手动创建 |
| createType | int | 是 | 创建方式：1-自动创建 2-手动创建 |
| complaintTime | string | 否 | 投诉时间，格式：2026-03-18 10:30:00，默认当前时间 |
| complaintPhone | string | 是 | 投诉电话，支持手机号/固话 |
| policyholderPhone | string | 否 | 投保人手机号 |
| policyholderName | string | 否 | 投保人姓名 |
| categoryId1 | int | 是 | 一级分类ID |
| categoryId2 | int | 是 | 二级分类ID |
| remark | string | 否 | 备注 |

**一线升级专用字段**（source=1时必填）:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| callTime | string | 是 | 进线时间 |
| callPhone | string | 是 | 进线号码 |
| upgradeReason | string | 是 | 升级原因 |
| relatedPolicy | string | 否 | 关联保单 |
| serviceRecord | string | 否 | 服务记录 |
| seatName | string | 是 | 接线坐席 |
| seatId | string | 否 | 坐席ID |

**其他来源字段**（source!=1时）:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| feedbackContent | string | 是 | 富文本内容 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "ticketId": 123,
    "ticketNo": "20260318000001",
    "status": 1
  }
}
```

---

### 2. 查询工单是否存在

用于判断是否需要追加反馈

**接口地址**: `GET /ticket/checkExist`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| complaintPhone | string | 是 | 投诉电话 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "exist": true,
    "ticketId": 123,
    "ticketNo": "20260318000001",
    "status": 2
  }
}
```

---

### 3. 工单列表

**接口地址**: `GET /ticket/list`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| page | int | 是 | 页码，从1开始 |
| pageSize | int | 是 | 每页数量，1-100 |
| ticketNo | string | 否 | 工单编号 |
| complaintPhone | string | 否 | 投诉电话 |
| status | int | 否 | 工单状态（单选） |
| statusList | array | 否 | 工单状态数组（多选），如[1,2,3] |
| assigneeId | int | 否 | 处理人ID |
| categoryId1 | int | 否 | 一级分类ID |
| startTime | string | 否 | 创建开始时间 |
| endTime | string | 否 | 创建结束时间 |
| keyword | string | 否 | 综合查询：投保人手机号/投诉电话/投保人姓名 |
| policyholderPhone | string | 否 | 投保人手机号 |
| policyholderName | string | 否 | 投保人姓名 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "ticketId": 123,
        "ticketNo": "20260318000001",
        "businessType": "车险业务",
        "source": 1,
        "sourceName": "一线升级",
        "status": 2,
        "statusName": "待处理",
        "complaintPhone": "13800138000",
        "policyholderPhone": "13900139000",
        "policyholderName": "王五",
        "categoryId1": 1,
        "categoryName1": "保司反馈",
        "categoryId2": 2,
        "categoryName2": "平安",
        "assigneeId": 100,
        "assigneeName": "张三",
        "createdBy": "李四",
        "createdAt": "2026-03-18 10:30:00",
        "updatedAt": "2026-03-18 10:30:00"
      }
    ],
    "total": 100,
    "page": 1,
    "pageSize": 20
  }
}
```

---

### 4. 工单详情

**接口地址**: `GET /ticket/detail`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "ticketId": 123,
    "ticketNo": "20260318000001",
    "businessType": "车险业务",
    "source": 1,
    "createType": 1,
    "status": 2,
    "complaintTime": "2026-03-18 10:00:00",
    "complaintPhone": "13800138000",
    "policyholderPhone": "13900139000",
    "policyholderName": "王五",
    "categoryId1": 1,
    "categoryName1": "保司反馈",
    "categoryId2": 2,
    "categoryName2": "平安",
    "assigneeId": 100,
    "assigneeName": "张三",
    "createdBy": "李四",
    "creatorId": 200,
    "createdAt": "2026-03-18 10:30:00",
    "updatedAt": "2026-03-18 10:30:00",
    "feedbackList": [
      {
        "feedbackId": 1,
        "callTime": "2026-03-18 10:00:00",
        "callPhone": "13800138000",
        "upgradeReason": "客户要求投诉",
        "categoryId1": 1,
        "categoryName1": "保司反馈",
        "categoryId2": 2,
        "categoryName2": "平安",
        "relatedPolicy": "POL202403180001",
        "serviceRecord": "客户反馈理赔进度慢",
        "seatName": "王五",
        "createdBy": "李四",
        "createdAt": "2026-03-18 10:30:00"
      }
    ]
  }
}
```

---

### 5. 修改工单

**接口地址**: `POST /ticket/update`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| businessType | string | 否 | 业务主体 |
| categoryId1 | int | 否 | 一级分类ID |
| categoryId2 | int | 否 | 二级分类ID |
| remark | string | 否 | 备注 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 6. 关闭工单

**接口地址**: `POST /ticket/close`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| closeReason | string | 否 | 关闭原因 |
| satisfaction | int | 否 | 满意度：1-5星 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 7. 挂起工单

**接口地址**: `POST /ticket/suspend`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| suspendType | int | 否 | 挂起类型：1-常规挂起 2-保司/系统异常挂起 |
| suspendReason | string | 否 | 挂起原因 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 8. 解除挂起

**接口地址**: `POST /ticket/unsuspend`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 9. 恢复工单

**接口地址**: `POST /ticket/resume`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 10. 追加反馈

**接口地址**: `POST /ticket/appendFeedback`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |

**一线升级字段**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| callTime | string | 是 | 进线时间 |
| callPhone | string | 是 | 进线号码 |
| upgradeReason | string | 是 | 升级原因 |
| categoryId1 | int | 是 | 一级分类ID |
| categoryId2 | int | 是 | 二级分类ID |
| relatedPolicy | string | 否 | 关联保单 |
| serviceRecord | string | 否 | 服务记录 |
| seatName | string | 是 | 接线坐席 |
| seatId | string | 否 | 坐席ID |

**其他来源字段**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| feedbackContent | string | 是 | 富文本内容 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

## 二、工单记录接口

### 1. 创建工单记录

**接口地址**: `POST /ticket/record/create`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| recordType | int | 是 | 记录类型：1-手动记录 2-上传录音 3-外呼记录 |
| recordTime | string | 否 | 记录时间，格式：2006-01-02 15:04:05，为空则取当前时间 |
| isAnswered | int | 否 | 是否接听：0-否 1-是，默认1 |
| duration | int | 否 | 通话时长（秒） |
| recordingUrl | string | 否 | 录音URL（上传录音时使用） |
| recordingName | string | 否 | 录音文件名 |
| remark | string | 否 | 备注 |
| callId | string | 否 | 关联通话ID（外呼记录时使用） |

**请求示例**:

```json
{
  "ticketId": 123,
  "recordType": 1,
  "recordTime": "2024-03-20 14:30:00",
  "isAnswered": 1,
  "duration": 120,
  "remark": "客户同意处理方案"
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "recordId": 456,
    "recordNo": "SR202603181430250123"
  }
}
```

---

### 2. 工单记录列表

**接口地址**: `GET /ticket/record/list`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "recordId": 456,
      "recordNo": "SR202603181430250123",
      "recordType": 3,
      "recordTypeName": "外呼记录",
      "recordTime": "2024-03-20 14:30:00",
      "isAnswered": 1,
      "duration": 120,
      "recordingUrl": "https://xxx.mp3",
      "recordingName": "录音文件.mp3",
      "remark": "客户同意处理方案",
      "createdBy": "张三",
      "createdAt": "2026-03-18 14:30:25",
      "callDetail": {
        "callId": "CALL202403180001",
        "callStartTime": "2026-03-18 14:30:00",
        "callEndTime": "2026-03-18 14:32:00",
        "seatName": "张三"
      }
    }
  ]
}
```

---

### 3. 更新工单记录

**接口地址**: `POST /ticket/record/update`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| recordId | int | 是 | 记录ID |
| isAnswered | int | 否 | 是否接听 |
| duration | int | 否 | 通话时长 |
| remark | string | 否 | 备注 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 4. 删除工单记录

**接口地址**: `POST /ticket/record/delete`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| recordId | int | 是 | 记录ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 5. 通用文件上传

**接口地址**: `POST /common/file/upload`

**请求方式**: `multipart/form-data`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| file | file | 是 | 文件 |
| fileType | string | 否 | 文件类型：image-图片, audio-音频, video-视频, document-文档, other-其他，默认other |
| bizId | int | 否 | 业务ID，用于生成文件路径 |
| bizType | string | 否 | 业务类型，如 ticket, record, user 等，默认default |

**文件类型说明**:

| 类型 | 说明 | 支持格式 |
|------|------|----------|
| image | 图片 | jpg, jpeg, png, gif, webp, bmp, svg |
| audio | 音频 | mp3, wav, ogg, aac, m4a |
| video | 视频 | mp4, mpeg, mov, avi, webm, ogg |
| document | 文档 | pdf, doc, docx, xls, xlsx, ppt, pptx, txt, csv, zip, rar |
| other | 其他 | 不限制格式 |

**文件限制**:
- 最大文件大小: 100MB

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "fileUrl": "https://assets-xxx.cos.ap-nanjing.myqcloud.com/image/ticket/2026/03/20/123_1710900000000.jpg",
    "fileName": "xxx.jpg",
    "fileType": "image",
    "fileSize": 1024000
  }
}
```

**错误码说明**:

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误，如未上传文件、文件类型不支持、文件过大等 |
| 500 | 服务器内部错误，如COS上传失败 |

---

## 三、分配管理接口

### 1. 手动分配

**接口地址**: `POST /ticket/assign`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| assigneeId | int | 是 | 处理人ID |
| remark | string | 否 | 分配备注 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 2. 批量分配

**接口地址**: `POST /ticket/batchAssign`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketIds | array | 是 | 工单ID数组，如[1,2,3] |
| assigneeId | int | 是 | 处理人ID |
| remark | string | 否 | 分配备注 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "successCount": 3,
    "failCount": 0
  }
}
```

---

### 3. 转分配

**接口地址**: `POST /ticket/transfer`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| assigneeId | int | 是 | 新处理人ID |
| remark | string | 否 | 转分配原因 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

## 四、字典接口

### 1. 获取字典类型列表

**接口地址**: `GET /dict/typeList`

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "dictKey": "serviceCategoryL1",
      "dictName": "服务分类一级"
    },
    {
      "dictKey": "serviceCategoryL2",
      "dictName": "服务分类二级"
    }
  ]
}
```

---

### 2. 获取字典数据

**接口地址**: `GET /dict/data`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| dictKey | string | 是 | 字典类型 |
| group | string | 否 | 分组值 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "value": "1",
      "label": "保司反馈",
      "sort": 1
    },
    {
      "value": "2",
      "label": "广告反馈",
      "sort": 2
    }
  ]
}
```

---

### 3. 获取级联字典

**接口地址**: `GET /dict/cascade`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| parentKey | string | 是 | 父级字典key |
| childKey | string | 是 | 子级字典key |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "value": "1",
      "label": "保司反馈",
      "children": [
        {
          "value": "1",
          "label": "国任"
        },
        {
          "value": "2",
          "label": "平安"
        }
      ]
    }
  ]
}
```

---

## 附录

### 工单状态枚举

| 值 | 名称 | 说明 |
|----|------|------|
| 1 | 待分配 | 新创建工单，未分配处理人 |
| 2 | 待处理 | 已分配处理人，未开始处理 |
| 3 | 处理中 | 处理人正在处理工单 |
| 4 | 挂起中 | 工单暂时无需处理 |
| 5 | 已关闭 | 工单处理完成 |

### 工单来源枚举

| 值 | 名称 | 说明 |
|----|------|------|
| 1 | 一线升级 | 一线坐席升级 |
| 2 | 系统自动创建 | 系统自动生成 |
| 3 | 手动创建 | 管理员手动创建 |

### 创建方式枚举

| 值 | 名称 | 说明 |
|----|------|------|
| 1 | 自动创建 | 系统自动创建 |
| 2 | 手动创建 | 人工手动创建 |

### 挂起类型枚举

| 值 | 名称 | 说明 |
|----|------|------|
| 1 | 常规挂起 | 常规原因挂起 |
| 2 | 异常挂起 | 保司/系统异常挂起 |

### 工单记录类型枚举

| 值 | 名称 | 说明 |
|----|------|------|
| 1 | 手动记录 | 手动录入 |
| 2 | 上传录音 | 上传录音文件 |
| 3 | 外呼记录 | 系统外呼记录 |

---

## 五、操作日志接口

### 1. 查询操作日志列表

**接口地址**: `GET /operationLog/list`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| module | string | 是 | 业务模块：ticket-工单, ticket_feedback-反馈, ticket_record-工单记录 |
| bizId | string | 是 | 业务ID |
| page | int | 否 | 页码，默认1 |
| pageSize | int | 否 | 每页数量，默认10 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "logId": 10001,
        "module": "ticket",
        "moduleName": "工单管理",
        "action": 1,
        "actionName": "新增",
        "bizId": "123",
        "bizNo": "20260318000001",
        "operatorId": 100,
        "operatorName": "张三",
        "operationDesc": "创建工单",
        "createdAt": "2026-03-18 10:30:00"
      },
      {
        "logId": 10002,
        "module": "ticket",
        "moduleName": "工单管理",
        "action": 2,
        "actionName": "修改",
        "bizId": "123",
        "bizNo": "20260318000001",
        "operatorId": 101,
        "operatorName": "李四",
        "operationDesc": "分配工单",
        "createdAt": "2026-03-18 12:01:10"
      }
    ],
    "total": 5,
    "page": 1,
    "pageSize": 10
  }
}
```

---

## 六、坐席档案接口

### 1. 获取坐席档案

**接口地址**: `GET /agent-profile`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| user_id | int | 是 | 用户ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 100,
    "username": "zhangsan",
    "nickname": "张三",
    "accept_order_switch": 1,
    "max_unfinished_tickets": 10,
    "emergency_priority": 1,
    "daily_max_tickets": 50,
    "auto_assign_enabled": 1,
    "created_at": "2026-03-18T10:30:00Z",
    "updated_at": "2026-03-18T12:00:00Z"
  }
}
```

---

### 2. 获取坐席档案列表

**接口地址**: `GET /agent-profile/list`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认10 |
| user_id | int | 否 | 用户ID |
| username | string | 否 | 用户名 |
| nickname | string | 否 | 昵称 |
| accept_order_switch | int | 否 | 接单开关筛选：0=关闭，1=开启 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 100,
        "username": "zhangsan",
        "nickname": "张三",
        "accept_order_switch": 1,
        "max_unfinished_tickets": 10,
        "emergency_priority": 1,
        "daily_max_tickets": 50,
        "auto_assign_enabled": 1,
        "created_at": "2026-03-18T10:30:00Z",
        "updated_at": "2026-03-18T12:00:00Z"
      }
    ],
    "total": 20
  }
}
```

---

### 3. 更新坐席档案

**接口地址**: `PUT /agent-profile`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| user_id | int | 是 | 用户ID |
| accept_order_switch | int | 否 | 接单开关：0=关闭，1=开启 |
| max_unfinished_tickets | int | 否 | 单人未完结工单上限 |
| emergency_priority | int | 否 | 紧急程度优先级：1=普通，2=高，3=紧急 |
| daily_max_tickets | int | 否 | 每日接单上限 |
| auto_assign_enabled | int | 否 | 自动分配开关：0=关闭，1=开启 |

**请求示例**:

```json
{
  "user_id": 100,
  "accept_order_switch": 1,
  "max_unfinished_tickets": 15,
  "emergency_priority": 2,
  "daily_max_tickets": 100,
  "auto_assign_enabled": 1
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 4. 批量更新坐席档案

**接口地址**: `PUT /agent-profile/batch`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| user_ids | array | 是 | 用户ID数组，如[1,2,3] |
| accept_order_switch | int | 否 | 接单开关：0=关闭，1=开启 |
| max_unfinished_tickets | int | 否 | 单人未完结工单上限 |
| emergency_priority | int | 否 | 紧急程度优先级：1=普通，2=高，3=紧急 |
| daily_max_tickets | int | 否 | 每日接单上限 |
| auto_assign_enabled | int | 否 | 自动分配开关：0=关闭，1=开启 |

**请求示例**:

```json
{
  "user_ids": [100, 101, 102],
  "accept_order_switch": 1,
  "max_unfinished_tickets": 20
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 5. 获取当前用户的坐席档案

**接口地址**: `GET /agent-profile/me`

**说明**: 获取当前登录用户的坐席档案信息

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 100,
    "username": "zhangsan",
    "nickname": "张三",
    "accept_order_switch": 1,
    "max_unfinished_tickets": 10,
    "emergency_priority": 1,
    "daily_max_tickets": 50,
    "auto_assign_enabled": 1,
    "created_at": "2026-03-18T10:30:00Z",
    "updated_at": "2026-03-18T12:00:00Z"
  }
}
```

---

### 6. 更新当前用户的坐席档案

**接口地址**: `PUT /agent-profile/me`

**说明**: 更新当前登录用户的坐席档案信息

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| accept_order_switch | int | 否 | 接单开关：0=关闭，1=开启 |
| max_unfinished_tickets | int | 否 | 单人未完结工单上限 |
| emergency_priority | int | 否 | 紧急程度优先级：1=普通，2=高，3=紧急 |
| daily_max_tickets | int | 否 | 每日接单上限 |
| auto_assign_enabled | int | 否 | 自动分配开关：0=关闭，1=开启 |

**请求示例**:

```json
{
  "accept_order_switch": 0,
  "daily_max_tickets": 30
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 字段说明

| 字段名 | 说明 |
|--------|------|
| accept_order_switch | 接单开关：0=关闭，1=开启 |
| max_unfinished_tickets | 单人未完结工单上限，默认10 |
| emergency_priority | 紧急程度优先级：1=普通，2=高，3=紧急，默认1 |
| daily_max_tickets | 每日接单上限，默认50 |
| auto_assign_enabled | 自动分配开关：0=关闭，1=开启，默认1 |

---

### 2. 查询操作日志详情

**接口地址**: `GET /operationLog/detail`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| logId | int | 是 | 日志ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "logId": 10002,
    "module": "ticket",
    "moduleName": "工单管理",
    "action": 2,
    "actionName": "修改",
    "bizId": "123",
    "bizNo": "20260318000001",
    "operatorId": 101,
    "operatorName": "李四",
    "operationDesc": "分配工单",
    "beforeData": {
      "status": 1,
      "assigneeId": 0
    },
    "afterData": {
      "status": 2,
      "assigneeId": 100
    },
    "diffData": {
      "status": {
        "before": 1,
        "after": 2
      },
      "assigneeId": {
        "before": 0,
        "after": 100
      }
    },
    "ipAddress": "192.168.1.100",
    "requestUrl": "/api/v1/ticket/assign",
    "requestMethod": "POST",
    "createdAt": "2026-03-18 12:01:10"
  }
}
```

---

### 3. 查询工单操作日志（快捷接口）

**接口地址**: `GET /operationLog/ticket`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| ticketId | int | 是 | 工单ID |
| page | int | 否 | 页码，默认1 |
| pageSize | int | 否 | 每页数量，默认10 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "logId": 10001,
        "module": "ticket",
        "moduleName": "工单管理",
        "action": 1,
        "actionName": "新增",
        "bizId": "123",
        "bizNo": "20260318000001",
        "operatorId": 100,
        "operatorName": "一线-xxx-张三",
        "operationDesc": "创建工单",
        "createdAt": "2025-03-11 11:59:40"
      },
      {
        "logId": 10002,
        "module": "ticket",
        "moduleName": "工单管理",
        "action": 2,
        "actionName": "修改",
        "bizId": "123",
        "bizNo": "20260318000001",
        "operatorId": 0,
        "operatorName": "SYSTEM",
        "operationDesc": "分配工单",
        "createdAt": "2025-03-11 12:01:10"
      },
      {
        "logId": 10003,
        "module": "ticket",
        "moduleName": "工单管理",
        "action": 2,
        "actionName": "修改",
        "bizId": "123",
        "bizNo": "20260318000001",
        "operatorId": 101,
        "operatorName": "二线-xxx-李四",
        "operationDesc": "处理工单",
        "createdAt": "2025-03-11 13:05:10"
      }
    ],
    "total": 5,
    "page": 1,
    "pageSize": 10
  }
}
```

---