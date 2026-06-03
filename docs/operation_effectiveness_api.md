# 坐席运营效能 API 文档

## 1. 部门报表

**接口地址**: `POST /api/v1/operationEffectiveness/departmentReport`

**接口说明**:
- 查询 `ads_customer_operation_incall_complaint_user` 的部门维度报表。
- 支持筛选：部门（多选）、坐席等级（多选）、日期区间。
- 日期改为区间：`startDate` + `endDate`，不传时默认当天（Asia/Shanghai）。
- 数据权限：按当前登录用户 `departmentId` 控制；若为 `1` 则可查全部，否则仅可查询本部门数据。

### 1.1 请求参数

| 参数名 | 类型 | 必填 | 说明 |
|---|---|---|---|
| departmentIds | []int64 | 否 | 部门ID数组，对应 `eggtart_department_id`，例如 `[1,2]` |
| seatLevels | []string | 否 | 坐席等级数组，对应 `eggtart_seat_level`，例如 `["A","B"]` |
| startDate | string | 否 | 开始日期，格式 `yyyy-MM-dd`；不传默认当天 |
| endDate | string | 否 | 结束日期，格式 `yyyy-MM-dd`；不传默认当天 |
| page | int | 否 | 页码，默认 `1` |
| pageSize | int | 否 | 每页条数，默认 `20`，最大 `200` |

**请求示例**:

```json
{
  "departmentIds": [1, 2],
  "seatLevels": ["A", "B"],
  "startDate": "2026-06-01",
  "endDate": "2026-06-07",
  "page": 1,
  "pageSize": 20
}
```

### 1.2 过滤逻辑

查询条件与实现保持一致：

```sql
WHERE date_time = CURDATE()
  AND DATE(operate_dt) >= :startDate
  AND DATE(operate_dt) < :endDateExclusive
```

其中：
- `startDate` = 入参 `startDate`（如 `2026-06-01`）
- `endDateExclusive` = 入参 `endDate + 1天`（如 `2026-06-08`）
- 当 `startDate`/`endDate` 均未传时，取当天（Asia/Shanghai）
- 当只传一个日期时，另一个日期自动补成相同值（等价于单天查询）
- `startDate` 不能大于 `endDate`
- 当 `departmentIds` 非空时追加：`eggtart_department_id IN (...)`
- 当 `seatLevels` 非空时追加：`eggtart_seat_level IN (...)`

`t_agent_daily_stats` 时长字段同步遵循同一时间范围与部门权限：
- 时间按 `created_at` 过滤：`created_at >= startDate 00:00:00` 且 `< endDate+1 00:00:00`
- 部门按 `department_id` 过滤，与报表主查询的部门数据权限一致

### 1.3 响应字段

| 字段 | 类型 | 说明 |
|---|---|---|
| departmentId | int64 | 部门ID |
| departmentIdNames | string | 部门名称（由 `departments` 表按 `departmentId` 匹配） |
| remainAmount | float64 | 总挽单金额：`SUM(remain_amount)` |
| stayPolicyRemainAmount | float64 | 保费保留金额：`SUM(stay_policy_remain_amount)` |
| closeRemainAmount | float64 | 关闭代扣金额：`SUM(close_remain_amount)` |
| refundPartRemainAmount | float64 | 部分未退金额：`SUM(refund_part_remain_amount)` |
| totalInboundCount | int64 | 总进线次数：`SUM(call_num)` |
| saveEfficiency | string | 挽单效率（百分比字符串）：`SUM(remain_amount) / SUM(operate_amount)`，示例 `41.00%` |
| stayPolicyRate | string | 保费保留率（百分比字符串）：`SUM(stay_policy_remain_amount) / SUM(operate_amount)`，示例 `20.00%` |
| closeRemainRate | string | 关闭代扣率（百分比字符串）：`SUM(close_remain_amount) / SUM(operate_amount)`，示例 `25.00%` |
| refundPartRemainRate | string | 部分未退率（百分比字符串）：`SUM(refund_part_remain_amount) / SUM(operate_amount)`，示例 `16.00%` |
| complaintPolicyPhoneNum | int64 | 投诉次数：`SUM(complaint_policy_phone_num)` |
| complaintRate | string | 投诉率（百分比字符串）：`SUM(complaint_policy_phone_num) / SUM(call_num)`，示例 `1.00%` |
| totalLoginDuration | string | 总登录时长（天时分秒）：`t_agent_daily_stats` 同部门 `loginDuration` 累加后格式化 |
| totalCallDuration | string | 总通话时长（天时分秒）：`t_agent_daily_stats` 同部门 `totalDuration` 累加后格式化 |
| totalIdleDuration | string | 总空闲时长（天时分秒）：`t_agent_daily_stats` 同部门 `idleDuration` 累加后格式化 |
| totalBusyDuration | string | 总置忙时长（天时分秒）：`t_agent_daily_stats` 同部门 `workPauseDuration` 累加后格式化 |

> 比率分母为 0 时返回 0。

### 1.4 响应示例

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "departmentId": 1,
        "departmentIdNames": "客服一部",
        "remainAmount": 15234.66,
        "stayPolicyRemainAmount": 8210.22,
        "closeRemainAmount": 4312.10,
        "refundPartRemainAmount": 2712.34,
        "totalInboundCount": 1032,
        "saveEfficiency": "37.00%",
        "stayPolicyRate": "20.00%",
        "closeRemainRate": "10.00%",
        "refundPartRemainRate": "7.00%",
        "complaintPolicyPhoneNum": 13,
        "complaintRate": "4.00%",
        "totalLoginDuration": "0天3时5分11秒",
        "totalCallDuration": "0天6时10分22秒",
        "totalIdleDuration": "0天0时55分33秒",
        "totalBusyDuration": "0天1时14分4秒"
      }
    ],
    "total": 12,
    "page": 1,
    "pageSize": 20
  }
}
```

### 1.5 错误说明

- `startDate` 格式非法时：`startDate格式错误，需为 yyyy-MM-dd`
- `endDate` 格式非法时：`endDate格式错误，需为 yyyy-MM-dd`
- `startDate > endDate` 时：`startDate不能大于endDate`
- 其余异常返回：`查询部门报表失败`

## 2. 坐席报表

**接口地址**: `POST /api/v1/operationEffectiveness/seatReport`

**接口说明**:
- 查询 `ads_customer_operation_incall_complaint_user` 的坐席维度报表。
- 支持筛选：部门（多选）、坐席等级（多选）、日期区间。
- 时间与权限规则对齐 `departmentReport`：未传日期默认当天；非部门1用户仅可查本部门。
- 仅统计 `eggtart_user_id IS NOT NULL` 的数据。
- 时长字段来自 `t_agent_daily_stats`，并且仅统计在 `ads_customer_operation_incall_complaint_user` 中命中的坐席。

### 2.1 请求参数

与 `departmentReport` 相同：`departmentIds`、`seatLevels`、`startDate`、`endDate`，并支持分页参数：`page`（默认1）、`pageSize`（默认20，最大200）。

### 2.2 响应字段（坐席平铺列表）

`list[]` 每条为一个坐席数据，字段如下：
- `operateDate`
- `eggtartUserId`、`eggtartDepartmentId`、`eggtartSeatLevel`、`userName`、`userEmail`
- `remainAmount`
- `stayPolicyRemainAmount`
- `closeRemainAmount`
- `refundPartRemainAmount`
- `saveEfficiency`（百分比字符串）
- `stayPolicyRate`（百分比字符串）
- `closeRemainRate`（百分比字符串）
- `refundPartRemainRate`（百分比字符串）
- `complaintPolicyPhoneNum`
- `complaintRate`（百分比字符串）
- `totalInboundCount`
- `totalLoginDuration`（天时分秒）
- `totalCallDuration`（天时分秒）
- `totalIdleDuration`（天时分秒）
- `totalBusyDuration`（天时分秒）

`summary`：
- 汇总口径字段与 `departmentReport.summary` 对齐（含 `totalInboundCount`）。
- `summary` 按全部筛选数据计算，不受当前页 `page/pageSize` 影响。

响应根字段补充：
- `total`：筛选后总条数（分页前）
- `page`、`pageSize`：当前分页信息

