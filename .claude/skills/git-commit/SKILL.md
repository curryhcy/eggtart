---
name: git-commit
description: "eggtart-backend 项目 Git Commit 规范。当需要提交代码、编写 commit message、了解提交格式时使用此 skill。触发词：commit、提交、git commit。"
---

# Commit 规范

## 提交消息格式

```
<type>: <subject>

- 修改点 1
- 修改点 2
- 修改点 3
```

- `type`：提交类型（必填）
- `subject`：简短描述（必填）
- 空行后列出详细修改内容（可选，建议复杂修改时添加）

## 提交类型 (Type)

| 类型 | 说明 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat: 添加部门批量导入接口` |
| `fix` | Bug 修复 | `fix: 修复呼损更新逻辑` |
| `refactor` | 代码重构（不改变行为） | `refactor: 优化工单列表查询` |
| `perf` | 性能优化 | `perf: 减少 Redis 查询次数` |
| `docs` | 文档更新 | `docs: 更新 API 文档` |
| `style` | 格式调整（不影响代码逻辑） | `style: 格式化代码` |
| `test` | 测试相关 | `test: 添加单元测试` |
| `chore` | 构建/工具/配置等杂项 | `chore: 调整定时任务执行频率` |

## 语言规范

- **所有 commit message 使用中文**
- 技术术语可保留英文（如 API、Redis、JSON、GORM 等）

## 示例

### 简单提交
```
feat: 添加部门批量导入接口
```

### 带详细修改列表
```
feat: 添加部门批量导入接口

- internal/dto 新增批量导入请求结构体
- internal/dao 新增 BatchCreate 方法
- internal/service 添加批量导入业务校验
- internal/controller 新增 BatchImportDepartments 接口
- internal/router/router.go 注册批量导入路由
```

### 修复
```
fix: 修复呼损更新逻辑

- 修复未接来电状态判断条件
- 添加空指针保护
```

### 重构
```
refactor: 优化工单列表查询

- 提取公共查询条件构建函数
- 统一分页响应封装
```

## 检查清单

- [ ] 使用中文描述
- [ ] 结尾无需句号
- [ ] 避免模糊描述如 "更新代码"、"修复问题"
- [ ] 复杂修改在空行后添加 `-` 开头的详细修改列表
- [ ] 修改列表使用动词开头，描述具体改动

## 分支检查

- **禁止在 main 等主分支直接提交**。执行 `git-commit` 前，先确认当前分支非主分支；若在主分支，需先 `git checkout -b <新分支>` 切换后再提交

## Claude Code 提交

使用 Claude Code 辅助提交时，commit message 末尾添加：

```
Co-Authored-By: Claude Opus 4.7 <noreply@anthropic.com>
```
