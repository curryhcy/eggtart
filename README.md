# eggTart 蛋挞 - 保险售后工单管理系统后端

<div align="center">

[![Go Version](https://img.shields.io/badge/Go-1.24-blue.svg)](https://golang.org/)
[![Gin Framework](https://img.shields.io/badge/Gin-1.11.0-green.svg)](https://github.com/gin-gonic/gin)
[![GORM](https://img.shields.io/badge/GORM-1.31.1-orange.svg)](https://gorm.io/)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**🍮 一个生产级别的保险行业售后工单管理后端系统**

</div>

## 📋 项目简介

eggTart（蛋挞）是一个专为保险行业设计的**售后客户投诉工单管理系统**后端，实现了从客户进线投诉到工单创建、分配、处理、关闭的全流程管理。

系统对接天润（ClinkCC）呼叫中心，支持坐席自动分配、录音上传、操作日志追踪、多业务线管理等核心功能，并内置完整的 RBAC 权限控制系统。

## 🎯 核心定位

- **业务场景**: 保险售后客户投诉处理
- **目标用户**: 二线客服团队、质量管理人员
- **系统规模**: 支持年处理工单 50万+
- **架构设计**: 三层架构 + 领域模型 + 容器化部署

## ✨ 功能特性

### 📝 核心工单管理
- ✅ 工单创建、查询、详情、修改、关闭
- ✅ 工单挂起/恢复流程
- ✅ 追加客户反馈
- ✅ 服务总结记录
- ✅ 工单状态全流程追踪

### 👥 分配机制
- ✅ 手动分配工单给坐席
- ✅ 批量分配工单
- ✅ 工单转分配
- ✅ 坐席每日接单限额
- ✅ 自动分配开关控制

### 📞 呼叫中心集成
- ✅ 对接天润 ClinkCC 呼叫中心 API
- ✅ 获取认证令牌
- ✅ 获取队列列表
- ✅ 接收通话任务回调
- ✅ 自动同步通话记录

### 🎙️ 通话记录管理
- ✅ 手动添加通话记录
- ✅ 上传录音文件（腾讯云 COS）
- ✅ 外呼记录管理
- ✅ 通话详情查询

### 🔐 权限管理（RBAC）
- ✅ **用户管理**：CRUD、状态控制
- ✅ **部门管理**：树形结构管理
- ✅ **角色管理**：角色创建与分配
- ✅ **权限管理**：细粒度权限控制
- ✅ **用户-角色关联**：多对多关系
- ✅ **角色-权限关联**：多对多关系
- ✅ JWT 认证中间件
- ✅ 权限验证中间件

### 🛠️ 工作台功能
- ✅ 客户信息快速查询
- ✅ 保单信息查询
- ✅ 历史通话记录查询
- ✅ 短信发送功能

### 📚 数据字典
- ✅ 服务分类管理
- ✅ 工单状态管理
- ✅ 工单来源管理
- ✅ 投诉类型管理
- ✅ 责任归属管理

### 📝 操作日志
- ✅ 自动记录所有增删改操作（GORM 插件）
- ✅ 支持修改前后差异对比
- ✅ 操作人、操作时间完整追踪

### 🔍 数据分析
- ✅ 工单处理时效统计
- ✅ 坐席绩效统计
- ✅ 满意度分析
- ✅ 业务线分布报表

## 🏗️ 技术架构

### 技术栈

| 层级 | 技术 | 版本 | 说明 |
|------|------|------|------|
| **语言** | Go | 1.24 | 静态编译，高性能 |
| **Web框架** | Gin | 1.11.0 | 轻量级高性能HTTP框架 |
| **ORM** | GORM | 1.31.1 | 优秀的Go ORM框架 |
| **数据库** | MySQL | 8.0 | 主数据存储 |
| **缓存** | Redis | 6 | 缓存、会话存储 |
| **认证** | JWT | v5 | JSON Web Token认证 |
| **配置** | Viper | 1.21.0 | 配置管理 |
| **日志** | Zerolog | 1.34.0 | 结构化日志 + Lumberjack轮转 |
| **云服务** | 腾讯云 | - | COS对象存储、CLS日志、OCR识别 |
| **容器化** | Docker | - | 多阶段构建 |
| **CI/CD** | GitHub Actions | - | 自动构建镜像到腾讯云 |

### 项目结构

```
eggtart/
├── cmd/                     # 应用入口
│   └── main.go             # 主程序启动
│
├── configs/                # 配置文件
│   └── config.yaml        # 主配置文件
│
├── internal/               # 内部业务代码（私有）
│   ├── controller/         # HTTP控制器（14个）
│   ├── service/            # 业务逻辑层（20+服务）
│   ├── dao/                # 数据访问层（Repository模式）
│   ├── dto/                # 数据传输对象
│   │   ├── enum/          # 枚举定义（通话状态等）
│   │   └── req/            # 请求结构体
│   ├── model/              # 数据模型（GORM，20+模型）
│   ├── middleware/         # Gin中间件
│   │   ├── auth.go         # JWT认证
│   │   ├── cors.go         # CORS跨域
│   │   └── permission.go   # 权限验证
│   ├── router/             # 路由配置
│   │   └── router.go       # 所有路由注册
│   ├── job/                # 定时任务管理
│   └── pkg/                # 内部工具包
│       └── gormplugin/     # GORM插件（操作日志）
│
├── pkg/                    # 公共基础设施（可导出）
│   ├── config/             # 配置加载
│   ├── database/           # MySQL + Redis初始化
│   ├── logger/             # 日志组件
│   ├── errno/              # 错误码定义
│   ├── utils/              # 工具函数（JWT、加密等）
│   ├── client/             # 第三方客户端
│   │   ├── clinkcc/        # 天润呼叫中心API
│   │   ├── sms/            # 短信客户端
│   │   └── milkteaapi/     # 奶茶点餐API
│   └── tencentyun/         # 腾讯云服务
│       ├── cos.go          # 对象存储
│       ├── cls.go          # 日志服务
│       ├── cdn.go          # CDN
│       └── ocr.go          # OCR文字识别
│
├── api/                    # API文档定义
│   └── v1/                 # v1版本API
│
├── build/                  # 构建相关
│   └── package/            # Docker构建文件
│
├── docs/                   # 项目文档
│   ├── ticket_api.md      # 工单API文档
│   ├── ticket-api.yaml    # OpenAPI规范
│   └── ticket_sql.sql     # 建表SQL
│
├── .github/
│   └── workflows/
│       └── build_and_deploy.yml  # CI/CD流程
│
├── docker-compose.yml      # 本地开发环境
├── go.mod                  # Go模块依赖
└── README.md              # 项目介绍（本文档）
```

### 架构设计

**三层架构**

```
┌─────────────┐
│  Controller  │  ← HTTP请求处理、参数校验
└──────┬──────┘
       │
┌──────▼──────┐
│   Service   │  ← 业务逻辑、事务处理
└──────┬──────┘
       │
┌──────▼──────┐
│     DAO     │  ← 数据访问、SQL查询
└─────────────┘
```

**工单状态流转**

```
┌──────────┐
│ 待分配   │
└────┬─────┘
     │
     ▼
┌──────────┐     ┌──────────┐
│ 待处理   │────▶│ 处理中   │
└────┬─────┘     └────┬─────┘
     │                │
     │                ▼
     │          ┌──────────┐
     │          │ 已关闭   │
     │          └──────────┘
     │                ▲
     │                │
     ▼          ┌─────┴─────┐
┌──────────┐────▶│ 处理中   │
│ 挂起中   │     └──────────┘
└──────────┘
```

**RBAC权限模型**

```
用户 (User)
     │
     ├─→ 用户角色 (UserRole) ─→ 角色 (Role)
     │                             │
     │                             └─→ 角色权限 (RolePermission) ─→ 权限 (Permission)
     │
     └───────────────────────────────────────────────────────────────────┘
```

## 🚀 快速开始

### 环境要求

- Go 1.24+
- MySQL 8.0+
- Redis 6+
- Docker & Docker Compose（可选）

### 1. 克隆项目

```bash
git clone <repository-url>
cd eggtart
```

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 启动基础设施

使用 Docker Compose 快速启动 MySQL 和 Redis：

```bash
docker-compose up -d
```

### 4. 配置数据库

修改 `configs/config.yaml` 中的数据库连接信息：

```yaml
database:
  host: 127.0.0.1
  port: 3306
  username: root
  password: your-password
  dbname: eggtart

read_database:
  host: 127.0.0.1
  port: 3306
  username: root
  password: your-password
  dbname: eggtart
```

执行 `docs/ticket_sql.sql` 建表语句创建数据库表结构。

### 5. 运行应用

```bash
go run cmd/main.go
```

服务启动后，访问：
- 健康检查: http://localhost:3000/healthz
- 就绪检查: http://localhost:3000/ready

### 6. 默认账号

初始化数据库后默认管理员账号：
- 用户名: `admin`
- 密码: `admin123`

## ⚙️ 配置说明

完整配置示例 `configs/config.yaml`：

```yaml
server:
  port: 3000                # 服务端口
  mode: release             # Gin模式：debug/release

jwt:
  secret: "your-secret-key" # JWT密钥
  expire_hours: 24          # Token过期时间（小时）

database:
  host: localhost
  port: 3306
  username: eggtart
  password: your-password
  dbname: eggtart
  max_idle_conns: 10        # 最大空闲连接
  max_open_conns: 100       # 最大打开连接

read_database:
  host: localhost           # 读库地址，未配置时读取会回退主库
  port: 3306
  username: eggtart
  password: your-password
  dbname: eggtart
  max_idle_conns: 10
  max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: your-password
  db: 10

log:
  level: info               # 日志级别
  filename: /app/logs/app.log
  max_size: 100             # 单个文件最大大小（MB）
  max_backups: 10           # 最多备份文件数
  max_age: 30               # 保留天数
  compress: true            # 是否压缩

clinkcc:
  api_url: "https://api-sh.clink.cn"      # 天润API地址
  api_key: "your-api-key"                 # API密钥
  api_secret: "your-api-secret"           # API密钥Secret
```

## 🐳 Docker 部署

### 构建镜像

```dockerfile
# 多阶段构建
FROM golang:1.24 AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/main.go

FROM alpine:3.18
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/configs ./configs
EXPOSE 3000
CMD ["./main"]
```

### 运行容器

```bash
docker build -f build/package/Dockerfile -t eggtart-backend .
docker run -d -p 3000:3000 \
  -v /path/to/configs:/app/configs \
  -v /path/to/logs:/app/logs \
  --name eggtart-backend \
  eggtart-backend
```

### Docker Compose

```yaml
version: '3.8'
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: 123456
      MYSQL_DATABASE: eggtart
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql

  redis:
    image: redis:6
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data

  backend:
    build:
      context: .
      dockerfile: build/package/Dockerfile
    ports:
      - "3000:3000"
    depends_on:
      - mysql
      - redis
    volumes:
      - ./configs:/app/configs
      - ./logs:/app/logs
```

## 🔄 CI/CD

项目使用 GitHub Actions 实现自动化构建和部署：

**触发条件**:
- 发布新版本时自动触发
- 支持手动触发

**流程**:
1. 检出代码
2. 获取最新标签作为版本号
3. 构建 Docker 镜像
4. 推送到腾讯云容器镜像服务（TCR）
5. 发送飞书通知构建结果

配置文件: [.github/workflows/build_and_deploy.yml](.github/workflows/build_and_deploy.yml)

## 📚 API 文档

完整的 API 文档请查看：
- [docs/ticket_api.md](docs/ticket_api.md) - 工单模块 API 文档（1000+ 行详细说明）
- [docs/ticket-api.yaml](docs/ticket-api.yaml) - OpenAPI 3.0 规范

### 主要 API 端点

```
POST   /api/v1/login          # 用户登录
GET    /api/v1/me             # 获取当前用户信息

# 工单管理
GET    /api/v1/tickets        # 获取工单列表
POST   /api/v1/tickets        # 创建工单
GET    /api/v1/tickets/:id    # 获取工单详情
PUT    /api/v1/tickets/:id    # 更新工单
POST   /api/v1/tickets/:id/close  # 关闭工单

# 工单分配
POST   /api/v1/tickets/assign      # 分配工单
POST   /api/v1/tickets/batch-assign # 批量分配

# 坐席管理
GET    /api/v1/agent/profiles  # 获取坐席档案列表
PUT    /api/v1/agent/profiles/:id  # 更新坐席配置

# RBAC
GET    /api/v1/users           # 用户列表
POST   /api/v1/users           # 创建用户
GET    /api/v1/roles           # 角色列表
POST   /api/v1/roles           # 创建角色
GET    /api/v1/permissions     # 权限列表
```

## 🗄️ 数据库设计

### 核心表

| 表名 | 说明 | 预估行数/年 |
|------|------|-------------|
| `t_ticket` | 工单主表 | 50万 |
| `t_ticket_feedback` | 工单反馈表 | 100万 |
| `t_ticket_record` | 工单通话记录表 | 150万 |
| `t_agent_profile` | 坐席档案表 | 数百 |
| `t_operation_log` | 操作日志表 | 300万+ |
| `dictionary_*` | 各类字典表 | 数十 |

### 权限系统表

| 表名 | 说明 |
|------|------|
| `users` | 用户表 |
| `departments` | 部门表 |
| `roles` | 角色表 |
| `permissions` | 权限表 |
| `user_roles` | 用户角色关联表 |
| `role_permissions` | 角色权限关联表 |

所有表均支持软删除，并包含 `created_at`、`updated_at`、`deleted_at` 字段。

## 👥 业务支持

### 支持的业务线

- ✅ 车险
- ✅ 健康险
- ✅ 寿险
- ✅ 意外险
- ✅ 其他险种（可扩展）

### 支持的工单来源

- ✅ 一线坐席升级
- ✅ 客户直接投诉
- ✅ 监管转办
- ✅ 其他渠道（可配置）

## 🔒 安全特性

- ✅ 密码使用 Bcrypt 加密存储
- ✅ JWT Token 认证
- ✅ 细粒度权限控制
- ✅ 操作日志完整记录
- ✅ CORS 跨域配置
- ✅ 支持 HTTPS 反向代理

## 📊 性能设计

- 数据库连接池配置
- Redis 缓存支持
- GORM 软删除优化
- 结构化日志高效写入
- Docker 容器化支持水平扩展

## 🧭 开发路线图

### 高优先级
- [ ] Token 刷新机制（Refresh Token）
- [ ] 权限缓存优化（Redis）
- [ ] 增加单元测试覆盖率
- [ ] 工单分配算法优化（负载均衡）

### 中优先级
- [ ] 密码强度策略
- [ ] 登录失败次数限制
- [ ] 验证码功能
- [ ] 数据导出（Excel）
- [ ] 大屏展示统计数据

### 低优先级
- [ ] 多因素认证 (2FA)
- [ ] OAuth2 集成
- [ ] SSO 单点登录
- [ ] API 限流
- [ ] 消息队列异步处理

## 🐛 常见问题

### Q: 连接数据库失败怎么办？

A: 检查：
1. 数据库是否启动
2. 连接地址、端口、用户名密码是否正确
3. 数据库是否已创建
4. 网络是否连通

### Q: JWT Token 无效？

A: 检查：
1. Token 是否正确传递：`Authorization: Bearer <token>`
2. JWT 密钥是否与配置一致
3. Token 是否已过期

### Q: 权限不足？

A: 检查：
1. 用户是否已分配角色
2. 角色是否已分配相应权限
3. 权限验证中间件是否正确配置

### Q: 编译错误？

A: 运行 `go mod tidy` 更新依赖。

---

<div align="center">
<strong>🍮 用心做好每一份售后工单管理</strong>
</div>
