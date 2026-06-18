# Lighthouse Backend - 完整功能清单

## ✅ 已实现功能

### 🔐 认证与授权
- [x] JWT Token 生成与验证
- [x] 用户登录接口
- [x] 用户注册接口
- [x] 密码 Bcrypt 加密
- [x] Token 过期时间配置
- [x] 认证中间件（AuthMiddleware）
- [x] 角色验证中间件（RoleMiddleware）
- [x] 权限验证中间件（PermissionMiddleware）

### 👤 用户管理 (User)
- [x] 创建用户 (POST /api/v1/users)
- [x] 获取用户列表 (GET /api/v1/users)
- [x] 获取用户详情 (GET /api/v1/users/:id)
- [x] 更新用户 (PUT /api/v1/users/:id)
- [x] 删除用户 (DELETE /api/v1/users/:id)
- [x] 根据用户名查找用户
- [x] 获取当前登录用户信息 (GET /api/v1/me)

### 🏢 部门管理 (Department)
- [x] 创建部门 (POST /api/v1/departments)
- [x] 获取部门列表 (GET /api/v1/departments)
- [x] 获取部门详情 (GET /api/v1/departments/:id)
- [x] 更新部门 (PUT /api/v1/departments/:id)
- [x] 删除部门 (DELETE /api/v1/departments/:id)

### 👔 角色管理 (Role)
- [x] 创建角色 (POST /api/v1/roles)
- [x] 获取角色列表 (GET /api/v1/roles)
- [x] 获取角色详情 (GET /api/v1/roles/:id)
- [x] 更新角色 (PUT /api/v1/roles/:id)
- [x] 删除角色 (DELETE /api/v1/roles/:id)

### 🔑 权限管理 (Permission)
- [x] 创建权限 (POST /api/v1/permissions)
- [x] 获取权限列表 (GET /api/v1/permissions)
- [x] 获取权限详情 (GET /api/v1/permissions/:id)
- [x] 更新权限 (PUT /api/v1/permissions/:id)
- [x] 删除权限 (DELETE /api/v1/permissions/:id)

### 🔗 用户角色关联 (UserRole - 中间表)
- [x] 为用户分配角色 (AssignRolesToUser)
- [x] 获取用户的所有角色 (GetUserRoles)
- [x] 移除用户的角色 (RemoveRolesFromUser)
- [x] 移除用户的所有角色 (RemoveAllRolesFromUser)

### 🔗 角色权限关联 (RolePermission - 中间表)
- [x] 为角色分配权限 (AssignPermissionsToRole)
- [x] 获取角色的所有权限 (GetRolePermissions)
- [x] 移除角色的权限 (RemovePermissionsFromRole)
- [x] 移除角色的所有权限 (RemoveAllPermissionsFromRole)

### 🏗️ 架构与基础设施
- [x] 三层架构 (Controller - Service - Repository)
- [x] 单例模式服务
- [x] 统一响应格式 (DTO)
- [x] CORS 中间件
- [x] 日志中间件
- [x] 错误处理
- [x] 配置文件管理 (Viper)
- [x] 数据库连接池 (GORM + MySQL)
- [x] 数据库自动迁移
- [x] 软删除支持

### 📦 工具与脚本
- [x] 初始化脚本 (cmd/init/main.go)
- [x] API 测试脚本 (test_api.ps1)
- [x] 完整文档

### 📚 文档
- [x] API 文档 (docs/AUTH_API.md)
- [x] 初始化指南 (docs/INIT_GUIDE.md)
- [x] 系统架构文档 (docs/AUTH_SYSTEM.md)
- [x] README 文档

## 📋 快速使用指南

### 1. 初始化数据库
```powershell
# 运行初始化脚本，创建表和默认数据
go run cmd/init/main.go
```

### 2. 启动服务
```powershell
# 启动后端服务
go run cmd/main.go
```

### 3. 测试 API
```powershell
# 运行测试脚本
.\test_api.ps1
```

### 4. 手动测试登录
```powershell
# 登录获取 Token
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/login" `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"username":"admin","password":"admin123"}'

# 使用 Token 访问接口
$headers = @{ Authorization = "Bearer YOUR_TOKEN" }
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/me" -Headers $headers
```

## 🎯 核心特性

### RBAC 权限模型
```
用户 (User) ──┐
             ├─→ 用户角色 (UserRole) ─→ 角色 (Role) ──┐
             │                                       ├─→ 角色权限 (RolePermission) ─→ 权限 (Permission)
             └─────────────────────────────────────┘
```

### JWT 认证流程
```
1. 用户登录 → 验证用户名密码 → 生成 JWT Token
2. 客户端保存 Token
3. 后续请求携带 Token → 中间件验证 Token → 提取用户信息 → 放行
4. 访问受保护资源 → 检查角色/权限 → 允许/拒绝
```

## 🔒 默认账号

**管理员账号：**
- 用户名: `admin`
- 密码: `admin123`
- 角色: 系统管理员 (admin)
- 权限: 超级管理员权限 (*)

## 📊 数据库表结构

### 主表
- `users` - 用户表
- `departments` - 部门表
- `roles` - 角色表
- `permissions` - 权限表

### 关联表
- `user_roles` - 用户角色关联表
- `role_permissions` - 角色权限关联表

所有表都包含：
- `id` - 主键
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 软删除时间

## 🔧 配置说明

### JWT 配置 (configs/config.yaml)
```yaml
jwt:
  secret: "your-secret-key-change-in-production"  # JWT 密钥（生产环境必须修改）
  expire_hours: 24  # Token 过期时间（小时）
```

### 数据库配置
```yaml
database:
  host: localhost
  port: 3306
  username: root
  password: 123456
  dbname: lighthouse
  max_idle_conns: 10
  max_open_conns: 100

read_database:
  host: localhost
  port: 3306
  username: root
  password: 123456
  dbname: lighthouse
  max_idle_conns: 10
  max_open_conns: 100
```

## 🚀 下一步建议

### 高优先级
- [ ] Token 刷新机制 (Refresh Token)
- [ ] 权限缓存 (Redis)
- [ ] 操作日志记录
- [ ] 单元测试

### 中优先级
- [ ] 密码强度策略
- [ ] 登录失败次数限制
- [ ] 验证码功能
- [ ] 邮箱验证

### 低优先级
- [ ] 多因素认证 (2FA)
- [ ] OAuth2 集成
- [ ] SSO 单点登录
- [ ] API 限流

## 📝 注意事项

1. **生产环境配置**
   - 修改 JWT 密钥为复杂字符串
   - 使用强密码策略
   - 启用 HTTPS
   - 配置适当的 CORS

2. **安全建议**
   - 定期更新依赖
   - 审查权限配置
   - 记录关键操作日志
   - 定期备份数据库

3. **性能优化**
   - 使用 Redis 缓存权限
   - 优化数据库查询
   - 添加索引
   - 使用连接池

## 🐛 常见问题

### Q: Token 无效
A: 检查 Token 是否正确传递，格式为 `Authorization: Bearer <token>`

### Q: 权限不足
A: 确保用户已分配角色，角色已分配权限

### Q: 登录失败
A: 检查用户名密码，确保用户状态为启用 (status=1)

### Q: 编译错误
A: 运行 `go mod tidy` 更新依赖

## 📧 技术支持

如有问题，请查看：
- 📖 [API 文档](./docs/AUTH_API.md)
- 🚀 [初始化指南](./docs/INIT_GUIDE.md)
- 🏗️ [系统架构](./docs/AUTH_SYSTEM.md)
