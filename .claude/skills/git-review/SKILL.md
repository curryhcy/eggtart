---
name: git-review
description: "Review 当前工作区或当前分支相对于 main 的代码改动。用于代码评审、发现潜在问题、检查架构合规性。触发词：review、code review、review changes、评审代码、检查改动。"
---

# Review 当前改动

> 本 skill 只输出评审结论，不自动修改代码。如需自动修复，请使用 `/simplify`。

当用户请求 review 当前代码改动时，执行以下步骤：

## 1. 确定 Review 范围

先执行以下命令了解当前状态：
```bash
git status --short
git branch --show-current
git log --oneline -10
```

- 如果当前不在 `main` 分支：获取当前分支与 `main` 分支的完整 diff，以及工作区未提交改动
  ```bash
  git diff main...HEAD
  git diff
  git diff --staged
  ```
- 如果当前在 `main` 分支：获取工作区（包括 staged 和 unstaged）的 diff
  ```bash
  git diff
  git diff --staged
  ```

> 注意：`git status --short` 中标记为 `??` 的未跟踪文件也要纳入 review 范围。

## 2. 编译检查

在继续深入 review 之前，先执行：
```bash
go build ./...
```

如果编译失败，直接标记为 🔴 严重问题，优先指出编译错误，后续 review 可适当简化。

## 3. 分析改动内容

逐文件阅读 diff，重点关注以下维度：

### 架构规范（结合本项目实际分层）

本项目典型分层为：
- `cmd/main.go`：程序入口，初始化数据库、Redis、路由等
- `internal/router/`：路由注册，Controller 初始化
- `internal/controller/`：处理 HTTP 请求，参数绑定、调用 Service、返回响应
- `internal/service/`：业务逻辑，调用 DAO 组合数据
- `internal/dao/`：数据访问层，通过 GORM 操作数据库
- `internal/dto/`：请求/响应结构体、公共 DTO
- `internal/dto/req/`：请求参数结构体
- `internal/model/`：GORM 模型定义
- `internal/job/`：定时任务调度
- `pkg/`：基础设施与工具包（logger、database、errno、utils 等）

重点关注：
- 新代码是否放在正确分层：请求 DTO 在 `internal/dto/req/` → Controller 在 `internal/controller/` → Service 在 `internal/service/` → DAO 在 `internal/dao/` → Model 在 `internal/model/`
- 依赖方向是否正确：`Controller → Service → DAO`，禁止 `DAO → Service`、`Controller → DAO`
- Controller 是否使用项目统一的响应封装：`dto.SuccessResponse(data)` / `dto.ErrorResponse(errno.ErrCodeInternal, "...")`
- DAO 是否通过 `database.GetDB()` / `database.GetReadDB()` 获取连接，并调用 `db.WithContext(ctx)`
- DAO 是否采用 Repository 模式：定义接口 + `NewXxxRepository(db)` 实现
- Service 是否通过单例/懒加载获取（如 `GetXxxService()`），避免在 Controller 中直接 `new`
- Cron Job 是否只负责调度，业务逻辑下沉到 Service 层（参考 `internal/job/cron_job.go` 与 `internal/service/`）
- 新增 HTTP 接口是否补齐四层：`internal/dto/req/` 定义参数 → `internal/service/` 实现逻辑 → `internal/controller/` 实现 Controller → `internal/router/router.go` 注册路由

### 代码质量
- **变量表意**：避免 `t`、`data` 等无意义命名
- **单一职责**：一个函数只做一件事，避免过大函数
- **Early return**：避免深层嵌套，优先使用提前返回
- **错误信息**：是否包含足够上下文，便于排查问题
- **N+1 查询**：是否有循环查库，是否可以改为批量查询
- **重复代码**：是否有大段重复逻辑或可提取的公共函数
- **被注释掉的废弃代码**：是否清理了不再使用的代码
- **空指针/越界/slice map 并发**：是否有潜在 panic 风险

### 性能与资源
- 是否有未预分配容量的 slice/map
- 是否有不必要的循环嵌套（如 O(n²) 去重）
- 是否有大事务或长连接未释放
- Redis 缓存：热点数据是否合理使用缓存
- 异步处理：是否使用 `goroutine + errgroup` 而非裸 goroutine

### 安全
- SQL 注入风险（是否使用原生拼接 SQL）
- 敏感信息是否误打印到日志
- 接口是否有越权访问风险

### 其他
- 导入顺序是否规范（stdlib → third-party → project）
- 新增的方法是否有明显的单测盲区
- JSON tag / gorm tag 是否完整
- 是否有不必要的 `fmt.Println` / `log.Printf`（项目统一使用 `pkg/logger` 的 zerolog 接口）
- 是否正确处理 `gorm.ErrRecordNotFound`
- Commit message 是否符合规范：`<type>: <subject>`，类型仅限 `feat | fix | refactor | perf | docs | chore`

## 4. 输出评审结论

按以下结构输出：

```markdown
## 改动概览
- 分支：`<current_branch>`
- 涉及文件：N 个
- 改动类型：feat / fix / refactor / perf / chore

## 发现的问题（按严重程度）

### 🔴 严重（建议必须修复）
1. **文件**: `path/to/file.go`
   - **问题**: ...
   - **建议**: ...

### 🟡 中等（建议优化）
1. **文件**: `path/to/file.go`
   - **问题**: ...
   - **建议**: ...

### 🟢 轻微（可后续改进）
1. **文件**: `path/to/file.go`
   - **问题**: ...
   - **建议**: ...

## 整体评价
- 优点：...
- 建议：...
```

如果改动很小且没有问题，直接输出简洁结论即可，例如：

```markdown
## 改动概览
- 分支：`feature/xxx`
- 涉及文件：2 个
- 改动类型：refactor

## 整体评价
本次改动结构清晰，无明显问题。
```
