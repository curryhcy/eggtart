package router

import (
	"lighthouse-backend/internal/controller"
	"lighthouse-backend/internal/middleware"
	"lighthouse-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRouter 初始化路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})
	// 添加腾讯云 CLB 健康检查路由 - 这是最重要的
	r.GET("/", func(c *gin.Context) {
		// 腾讯云健康检查需要返回 200 状态码
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Service is running",
			"service": "eggtart-api",
		})
	})

	// 添加专门的健康检查端点
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Health check passed",
		})
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Health check passed",
		})
	})

	// 使用中间件
	r.Use(middleware.Cors())
	// 设置中间件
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

		// 可选：添加公开的健康检查端点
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
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Endpoint not found",
			"path":  c.Request.URL.Path,
		})
	})

	return r
}
