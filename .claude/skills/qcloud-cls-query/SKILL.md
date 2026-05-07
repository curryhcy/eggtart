---
name: qcloud-cls-query
description: "查询腾讯云 CLS（日志服务）日志的命令行工具。当需要搜索日志、排查线上问题、查询 CLS topic 数据时使用此 skill。触发词：CLS、日志查询、日志搜索、SearchLog、topic_id、线上排查、log search"
---

# 腾讯云 CLS 日志查询

通过 SearchLog API 查询腾讯云日志服务（CLS）的命令行工具。

## 环境准备

```bash
pip install tencentcloud-sdk-python-cls

# 设置凭证（必填）
# 在 https://console.cloud.tencent.com/cam/capi 获取 SecretId 和 SecretKey
export TENCENTCLOUD_SECRET_ID="REDACTED_TENCENT_SECRET_ID"
export TENCENTCLOUD_SECRET_KEY="REDACTED_TENCENT_SECRET_KEY"
```

**注意**：凭证必须通过 `export` 导出为环境变量。如果 `.bashrc` 中只写了 `VAR=value` 而没有 `export`，脚本无法读取。可以用以下方式确认：

```bash
echo "SECRET_ID set: ${TENCENTCLOUD_SECRET_ID:+yes}"
# 如果输出为空，需要 export：
export TENCENTCLOUD_SECRET_ID=xxx
export TENCENTCLOUD_SECRET_KEY=xxx
```

## 使用方式

```bash
python3 cls_query.py \
  --region ap-nanjing \
  --topic-id "your-topic-id" \
  --from "2026-04-01 15:10:00" \
  --to "2026-04-01 15:20:00" \
  --query "*"
```

## 参数说明

| 参数 | 必填 | 说明 |
|---|---|---|
| `--region` | 是 | 地域，如 `ap-guangzhou`、`ap-nanjing`、`ap-beijing` |
| `--topic-id` | 是 | 日志主题 ID |
| `--from` | 是 | 起始时间 |
| `--to` | 是 | 结束时间 |
| `--query` | 否 | CQL 查询语句（默认 `*` 查询全部） |
| `--limit` | 否 | 每次请求返回条数，最大 1000（默认 100） |
| `--sort` | 否 | `asc` 或 `desc`（默认 `desc`） |

## 时间格式

支持：`YYYY-MM-DD`、`YYYY-MM-DD HH:MM`、`YYYY-MM-DD HH:MM:SS`、`YYYY-MM-DD HH:MM:SS.mmm`

## 输出格式

脚本根据查询类型自动选择输出：

### 普通检索查询（无 `| select`）

返回 JSON 数组，每条记录包含元数据（`Time`、`TopicId`、`Source`、`FileName`）和解析后的结构化对象 `LogJson`。自动基于 Context 分页获取所有匹配日志。

### SQL 聚合查询（含 `| select`）

当查询包含 `| select` 时（如 `* | select count(*) as cnt`），CLS API 返回聚合结果在 `AnalysisRecords` 字段中（不是 `Results`）。脚本会自动识别并输出聚合结果。

示例输出：
```json
[{"cnt": "26652341"}]
```

**注意**：聚合结果中的数值是字符串类型。

## 已知 Topic

| Topic ID | 名称             | 地域 |
|---|----------------|---|
| `4bd8b242-366f-4687-88f9-ad861d6b107a` | eggtart-docker | ap-nanjing |

## 查询语法（CQL）

使用 CQL 语法（`SyntaxRule=1`）。完整参考：[CQL 语法规则](https://cloud.tencent.com/document/product/614/47044)

### 基础运算符

| 语法 | 说明 | 示例 |
|---|---|---|
| `key:value` | 键值匹配 | `level:ERROR` |
| `value` | 全文检索 | `ERROR` |
| `AND` / `and` | 逻辑与 | `level:ERROR AND pid:1234` |
| `OR` / `or` | 逻辑或 | `level:(ERROR OR WARNING)` |
| `NOT` / `not` | 逻辑非 | `NOT level:INFO` |
| `()` | 分组 | `level:(ERROR OR WARNING) AND pid:1234` |
| `"..."` / `'...'` | 短语搜索（精确匹配顺序） | `filepath:"/var/log/access.log"` |
| `*` | 通配符（零个或多个字符，不支持前缀通配） | `host:www.test*.com` |
| `>`, `>=`, `<`, `<=`, `=` | 数值范围 | `status>400` |
| `\` | 转义特殊字符 | `body:user_name\:bob` |
| `key:*` | 字段存在 | `url:*` |
| `key:""` | 字段存在但为空 | `url:""` |

### 常用查询示例

```
# 全部日志
*

# 字段匹配
status:500
level:ERROR

# 组合过滤
level:ERROR AND path:/api/v1/users

# 失败请求（status > 400）
status>400

# 失败的 GET 请求
method:GET AND status>400

# ERROR 或 WARNING 级别
level:(ERROR OR WARNING)

# 排除 INFO 级别
NOT level:INFO

# 来源 IP 过滤
__SOURCE__:192.168.1.*

# 来源文件过滤
__FILENAME__:"/var/log/access.log"

# 容器元数据
__TAG__.container_name:nginx

# SQL 聚合：按分钟统计错误数
method:GET AND status>400 | select histogram(__TIMESTAMP__, interval 1 minute) as t, count(*) as cnt group by t limit 1000

# SQL 聚合：Top 5 URL
* | select URL, count(*) as cnt group by URL order by cnt desc limit 5
```

### CQL 与 Lucene 的区别

- CQL 运算符不区分大小写（`AND` = `and`）
- CQL 将斜杠视为 AND（非 Lucene 的 OR），所以 `/v1/app_config` 意味着两个词都必须匹配
- CQL 支持短语搜索中使用通配符（`"/var/log/acc*.log"`）
- 判断字段是否存在用 `key:*`，不是 `_exists_:key`

## SQL 分析能力

CLS SQL（`| select` 之后的部分）基于 Presto SQL 语法，支持较丰富的分析能力。

### 已验证支持的特性

| 特性 | 示例 |
|---|---|
| 子查询嵌套（至少 2 层） | `select ... from (select ... from log) as t` |
| 自连接（self-join） | `(select ... from log) as t1 left join (select ... from log) as t2 on ...` |
| `CASE WHEN` | `case when x > 60 then '1min+' else '<1min' end` |
| 条件聚合 | `sum(case when x > 300 then 1 else 0 end)` |
| `HAVING` | `group by device_id having count(*) > 1` |
| `count(distinct expr)` | `count(distinct floor(__TIMESTAMP__ / 60000))` |
| 数学函数 | `floor()`, `max() - min()` 等 |
| `LIKE` 过滤 | `where query not like '%sequence%'` |
| 带引号的列名 | `"X-Device-ID"` (含特殊字符的列名需双引号) |

### 字符串字面量

SQL 中的字符串必须用**单引号**，不能用双引号。双引号用于列名引用：
```sql
-- 正确
case when x > 60 then '01_gt_1min' end
-- 错误（会报 Column 'xxx' cannot be resolved）
case when x > 60 then "01_gt_1min" end
```

### 性能注意事项

- **普通检索查询**（无 `| select`）会自动分页获取所有匹配结果，数据量大时很慢
- **SQL 聚合查询**（含 `| select`）直接返回聚合结果，通常很快
- 优先使用 SQL 聚合而非普通检索
- 时间窗口从小到大逐步扩展（先 5min 验证 SQL 正确性，再扩到 1h/6h/21h）
- 自连接在数十万级记录（如 6 小时窗口）下可正常工作
- `__TIMESTAMP__` 是毫秒级 Unix 时间戳，做分钟粒度归集用 `floor(__TIMESTAMP__ / 60000)`

### 常用分析模式

**按时间桶统计：**
```sql
* | select histogram(__TIMESTAMP__, interval 1 minute) as t, count(*) as cnt group by t limit 1000
```

**分组后按阈值累计统计：**
```sql
"app attr config" | select
  count(*) as total,
  sum(case when span_s > 60 then 1 else 0 end) as gt_1min,
  sum(case when span_s > 300 then 1 else 0 end) as gt_5min
from (
  select device_id, (max(__TIMESTAMP__) - min(__TIMESTAMP__)) / 1000 as span_s
  from log group by device_id having count(*) > 1
)
```

**自连接关联不同类型日志：**
```sql
message:Request and method_path:"GET /v1/app_config" | select
  count(*) as total,
  sum(case when seq_count > 0 then 1 else 0 end) as with_seq
from (
  select "X-Device-ID" as did from log
  where query not like '%sequence%'
  group by "X-Device-ID" having count(*) > 1
) as t1
left join (
  select "X-Device-ID" as did2, count(*) as seq_count
  from log where query like '%sequence%'
  group by "X-Device-ID"
) as t2 on t1.did = t2.did2
```

**N 分钟粒度去重（消除并发/重试噪音）：**
```sql
-- 1分钟粒度：floor(__TIMESTAMP__ / 60000)
-- 2分钟粒度：floor(__TIMESTAMP__ / 120000)
-- 5分钟粒度：floor(__TIMESTAMP__ / 300000)
-- 10分钟粒度：floor(__TIMESTAMP__ / 600000)
select device_id,
  count(distinct floor(__TIMESTAMP__ / 300000)) as distinct_slots,
  max(floor(__TIMESTAMP__ / 300000)) - min(floor(__TIMESTAMP__ / 300000)) as span_units
from log group by device_id
having count(distinct floor(__TIMESTAMP__ / 300000)) > 1
```

### CQL + SQL 组合注意

- CQL 部分（`|` 之前）做粗过滤，SQL 部分（`|` 之后）做精确分析
- CQL 的 `key:*` 会匹配空字符串 `""`，如需排除空值要在 SQL 中 `where field != ''`
- CQL 中 `/v1/app_config` 会被拆成 `v1 AND app_config` 两个词匹配（斜杠视为 AND），如需精确匹配用引号
- SQL 中的 `from log` 指当前 CQL 过滤后的结果集

## API 参考

基于 [SearchLog API](https://cloud.tencent.com/document/product/614/56447)（版本：2020-10-16）。
域名：`cls.tencentcloudapi.com`。单个 topic 最大 15 个并发查询。
