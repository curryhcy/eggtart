package router

import (
	"eggtart-backend/internal/controller"
	"eggtart-backend/internal/middleware"
	"eggtart-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRouter 初始化路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 重要：健康检查端点放在所有中间件之前
	// 1. 根路径健康检查（很多负载均衡器默认检查）
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "lighthouse-backend",
		})
	})

	// 2. 标准 Kubernetes 健康检查路径
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "lighthouse-backend",
		})
	})

	// 3. 兼容性健康检查路径
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "lighthouse-backend",
		})
	})

	// 4. 就绪检查路径（无脑返回成功）
	r.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ready",
			"service": "lighthouse-backend",
		})
	})

	// 使用中间件（健康检查端点不受这些中间件影响）
	r.Use(middleware.Cors())
	r.Use(logger.FullLogger(true, true))

	// 初始化控制器
	authCtrl := controller.NewAuthController()
	userCtrl := controller.NewUserController()
	departmentCtrl := controller.NewDepartmentController()
	roleCtrl := controller.NewRoleController()
	permissionCtrl := controller.NewPermissionController()
	clinkCtrl := controller.NewClinkController()

	// 公开路由（无需认证）
	public := r.Group("/api/v1")
	{
		public.POST("/login", authCtrl.Login)
		public.POST("/register", authCtrl.Register)

		// API 层的健康检查（仍然公开）
		public.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"message": "API health check passed",
			})
		})
	}

	// API 路由组（需要认证）
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware()) // 应用 JWT 认证中间件
	{
		v1 := api.Group("/v1")
		{
			// 当前用户信息
			v1.GET("/me", authCtrl.GetUserInfo)

			// 用户相关路由
			users := v1.Group("/users")
			{
				users.GET("", userCtrl.GetUsers)
				users.GET("/:id", userCtrl.GetUserByID)
				users.POST("", userCtrl.CreateUser)
				users.PUT("/:id", userCtrl.UpdateUser)
				users.DELETE("/:id", userCtrl.DeleteUser)
			}

			// 部门相关路由
			departments := v1.Group("/departments")
			{
				departments.GET("", departmentCtrl.GetDepartments)
				departments.GET("/:id", departmentCtrl.GetDepartmentByID)
				departments.POST("", departmentCtrl.CreateDepartment)
				departments.PUT("/:id", departmentCtrl.UpdateDepartment)
				departments.DELETE("/:id", departmentCtrl.DeleteDepartment)
			}

			// 角色相关路由
			roles := v1.Group("/roles")
			{
				roles.GET("", roleCtrl.GetRoles)
				roles.GET("/:id", roleCtrl.GetRoleByID)
				roles.POST("", roleCtrl.CreateRole)
				roles.PUT("/:id", roleCtrl.UpdateRole)
				roles.DELETE("/:id", roleCtrl.DeleteRole)
			}

			// 权限相关路由
			permissions := v1.Group("/permissions")
			{
				permissions.GET("", permissionCtrl.GetPermissions)
				permissions.GET("/:id", permissionCtrl.GetPermissionByID)
				permissions.POST("", permissionCtrl.CreatePermission)
				permissions.PUT("/:id", permissionCtrl.UpdatePermission)
				permissions.DELETE("/:id", permissionCtrl.DeletePermission)
			}

			// 天润相关路由
			clinkcc := v1.Group("/clinkcc")
			{
				clinkcc.POST("/authToken", clinkCtrl.GetAuthToken)
				clinkcc.POST("/agentToken", clinkCtrl.GetAgentToken)
			}
		}
	}

	// 添加一个全局的 404 处理
	r.NoRoute(func(c *gin.Context) {
		// 如果是健康检查路径的变种，也返回成功
		if c.Request.URL.Path == "/healthcheck" ||
			c.Request.URL.Path == "/livez" ||
			c.Request.URL.Path == "/readyz" {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"service": "lighthouse-backend",
			})
			return
		}

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Endpoint not found",
			"path":  c.Request.URL.Path,
		})
	})

	return r
}
