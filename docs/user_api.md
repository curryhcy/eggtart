# 用户管理接口文档

## 1. 创建用户

### 接口信息

- **URL**: `POST /api/v1/users`
- **Content-Type**: `application/json`
- **认证**: Bearer Token

### 请求参数

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 否 | 密码，不传则使用默认密码 |
| phone | string | 是 | 手机号 |
| user_id_card | string | 否 | 用户身份证号 |
| nickname | string | 是 | 姓名 |
| email | string | 是 | 邮箱 |
| department_id | uint | 是 | 部门ID |
| status | int/bool | 是 | 状态：1=启用，0=禁用 |
| role_ids | []uint | 是 | 角色ID列表 |
| sync_to_ti | bool | 否 | 是否同步到天润系统（qnos 非空时生效） |
| qnos | []string | 否 | 天润员工组队列编号 |
| accept_order_switch | int/bool | 否 | 接单开关：1=开启，0=关闭 |
| sync_to_milk_tea | bool | 否 | 是否同步到奶茶 management-be-go |
| kefu_level | int | 否 | 奶茶客服级别（sync_to_milk_tea=true 时生效） |

### 请求示例

```json
{
  "username": "zhangsan",
  "phone": "13800138001",
  "user_id_card": "110101199001011234",
  "nickname": "张三",
  "email": "zhangsan@example.com",
  "department_id": 1,
  "status": 1,
  "role_ids": [1, 2],
  "sync_to_ti": true,
  "qnos": ["queue1", "queue2"],
  "accept_order_switch": 1,
  "sync_to_milk_tea": true,
  "kefu_level": 1
}
```

### 响应参数

| 字段 | 类型 | 说明 |
|------|------|------|
| code | int | 状态码：200=成功 |
| message | string | 提示信息 |
| data | object | 用户数据 |

### 响应示例（成功）

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "username": "zhangsan",
    "phone": "13800138001",
    "nickname": "张三",
    "email": "zhangsan@example.com",
    "department_id": 1,
    "status": 1,
    "role_ids": [1, 2],
    "sync_to_ti": true,
    "qnos": ["queue1", "queue2"],
    "accept_order_switch": 1,
    "sync_to_milk_tea": true,
    "kefu_level": 1
  }
}
```

### 响应示例（失败）

```json
{
  "code": 500,
  "message": "同步奶茶失败(登录): support login failed: code=xxx message=xxx",
  "data": null
}
```

### 业务说明

1. **同步天润**: `sync_to_ti=true` 且 `qnos` 非空时，会自动在天润系统创建话机和坐席
2. **同步奶茶**: `sync_to_milk_tea=true` 时，会用**当前操作人邮箱**登录奶茶获取 token，然后调用 `/user/create` 创建用户
   - 奶茶端 `role` 固定为 `"customer_service"`（外包客服）
   - 奶茶端 `pages` 固定为 `[195, 205, 220, 207]`
   - 奶茶端 `kefu_level` 取自请求参数
3. **失败回滚**: 奶茶同步失败时，本地已创建的用户会被软删除（回滚），接口返回错误

---

## 2. 批量导入用户（Excel）

### 接口信息

- **URL**: `POST /api/v1/users/batch-import`
- **Content-Type**: `multipart/form-data`
- **认证**: Bearer Token

### 请求参数

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| file | file | 是 | Excel 文件，最大 5MB，最多 500 行 |

### Excel 模板

第 1 行为表头，第 2 行起为数据。表头固定如下：

| 列 | 表头 | 必填 | 说明 |
|----|------|------|------|
| A | 用户名 | 是 | 登录用户名，不可重复 |
| B | 姓名 | 是 | 用户姓名 |
| C | 邮箱 | 是 | 邮箱地址 |
| D | 手机号 | 是 | 手机号 |
| E | 部门 | 是 | 部门名称，须与系统中部门名称一致 |
| F | 角色 | 是 | 角色名称，多个用英文逗号分隔，须与系统中角色名称一致 |
| G | 状态 | 是 | 启用/禁用/1/0/true/false |
| H | 是否同步天润 | 否 | 是/否/1/0/true/false |
| I | 员工组Qnos | 否 | 天润员工组队列编号，多个用英文逗号分隔（同步天润时必填） |
| J | 是否同步奶茶 | 否 | 是/否/1/0/true/false |
| K | 客服级别 | 否 | 数字，同步奶茶时必填 |
| L | 身份证号 | 否 | 15位或18位，填写时校验格式与18位校验位 |

### 请求示例

```bash
curl -X POST https://api.example.com/api/v1/users/batch-import \
  -H "Authorization: Bearer <token>" \
  -F "file=@users.xlsx"
```

### 响应参数

| 字段 | 类型 | 说明 |
|------|------|------|
| code | int | 状态码：200=成功 |
| message | string | 提示信息 |
| data.total | int | 导入总行数 |
| data.success | int | 成功创建数 |
| data.failed | int | 失败数 |
| data.file_url | string | 失败详情 Excel 下载地址（有失败时返回） |

### 响应示例（全部成功）

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total": 100,
    "success": 100,
    "failed": 0,
    "file_url": ""
  }
}
```

### 响应示例（部分失败）

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total": 100,
    "success": 95,
    "failed": 5,
    "file_url": "https://assets-1312649216.cos.ap-nanjing.myqcloud.com/user-batch-import/2026/05/06/failed_1714981234.xlsx"
  }
}
```

### 失败详情 Excel 格式

| 行号 | 用户名 | 手机号 | 失败原因 |
|------|--------|--------|----------|
| 3 | lisi | 13800138002 | 用户名已存在 |
| 5 | wangwu | 13800138004 | 部门不存在 |
| 8 | zhaoliu | 13800138007 | 同步奶茶失败: 无法获取当前操作人邮箱 |

### 业务说明

1. **逐行处理**: 每行独立创建，单行失败不影响其他行
2. **名称映射**: 部门和角色按名称自动映射为 ID，名称须与系统中完全一致
3. **状态解析**: 支持 `启用/禁用/1/0/true/false` 多种写法
4. **同步开关**: `同步天润` 和 `同步奶茶` 支持 `是/否/1/0/true/false` 多种写法
5. **失败回滚**: 单行同步奶茶/天润失败时，该行本地用户会被软删除并计入失败
6. **奶茶同步**: 使用当前操作人邮箱登录奶茶，Role 固定为 `customer_service`，Pages 固定为 `[195, 205, 220, 207]`
