# LLM 外溢风险预警

## 触发规则

`t_llm_analysis_result` 落库后，按 `main_unique_id` 统计风险标签（不校验 `hit`）。目标 `sub_type` 优先作为标签，否则使用目标 `category`。同一标签达到 3 条或不同标签达到 5 种时，每通电话生成一次预警，并向坐席同部门下启用的 `yxgl` 用户投递站内信。

坐席用户通过同一 `main_unique_id` 下最新的 `t_ti_call_record.cno` 关联 `users.id`；`cno` 支持去除前导零后匹配用户 ID。`t_task_call` 仅用于获取进线时间和客户手机号。

风险标签统计读取主库，确保能够看到当前刚写入的 LLM 结果；`t_task_call` 和 `t_ti_call_record` 查询读取从库。

> 临时灰度策略：系统仍计算并记录日志中的真实主管接收人，但站内信暂时只投递给 `users.id=310`，由前端通过站内信 `poll` 接口获取并弹窗，不会额外发送风险 SSE 事件，也不会投递给其他主管。

建表前请执行 [`llm_risk_alert.sql`](./llm_risk_alert.sql)。

## 分页查询

- 方法：`GET`
- 路径：`/api/v1/llm-risk-alerts`
- 鉴权：登录 Token
- 数据范围：拥有 `admin` 角色的用户可查看全部数据，其他用户仅可查看当前所属部门；兼容历史角色数据，不以 `roles.status` 判断角色是否有效

查询参数：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| page | int | 页码，默认 1 |
| pageSize | int | 每页数量，默认 20，最大 100 |
| departmentId | int | 部门 ID；管理员可按指定部门筛选，不传则查询全部，非管理员传入时不生效，仍仅查看本人所属部门 |
| startTime | string | 进线开始时间，`YYYY-MM-DD` 或 `YYYY-MM-DD HH:mm:ss` |
| endTime | string | 进线结束时间，`YYYY-MM-DD` 或 `YYYY-MM-DD HH:mm:ss` |
| seatName | string | 坐席名称模糊匹配 |
| riskTag | string | 风险标签精确匹配 |

`riskHits` 返回结构示例：

```json
[
  {"tag": "LEGAL_ACTION", "count": 2}
]
```
