package router

import (
	"eggtart-backend/internal/controller"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/middleware"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter 初始化路由
func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// 全局中间件
	r.Use(
		middleware.Cors(),
		logger.FullLogger(true, true),
	)

	// 初始化 DAO - 需要传入数据库连接
	taskCallDao := dao.NewTaskCall(db) // 使用 NewTaskCall 函数初始化

	// 初始化服务层 - 传入 DAO 实例
	taskCallService := service.NewTaskCallService(taskCallDao)

	// 初始化控制器
	authCtrl := controller.NewAuthController()
	userCtrl := controller.NewUserController()
	departmentCtrl := controller.NewDepartmentController()
	roleCtrl := controller.NewRoleController()
	permissionCtrl := controller.NewPermissionController()
	clinkCtrl := controller.NewClinkController()
	tiTaskCtrl := controller.NewTaskCallController(taskCallService)

	// API 路由组
	api := r.Group("/api")

	// 公开路由（无需认证）
	public := api.Group("/v1")
	{
		public.POST("/login", authCtrl.Login)
		public.POST("/register", authCtrl.Register)
		public.POST("/tiCallBack", tiTaskCtrl.TiCallBack)
	}

	// 受保护路由（需要认证）
	protected := api.Group("/v1")
	protected.Use(middleware.AuthMiddleware()) // 应用 JWT 认证中间件
	{
		// 当前用户信息
		protected.GET("/me", authCtrl.GetUserInfo)

		// 用户管理
		userRoutes(protected, userCtrl)

		// 部门管理
		departmentRoutes(protected, departmentCtrl)

		// 角色管理
		roleRoutes(protected, roleCtrl)

		// 权限管理
		permissionRoutes(protected, permissionCtrl)

		// 天润相关
		clinkRoutes(protected, clinkCtrl)

		// 天润任务
		tiTaskCtrlRoutes(protected, tiTaskCtrl)
	}

	return r
}

func tiTaskCtrlRoutes(protected *gin.RouterGroup, taskCall *controller.TaskCallController) {
	taskCalls := protected.Group("/taskCall")
	{
		taskCalls.POST("/addTaskCall", taskCall.AddTaskCall)
	}

}

// userRoutes 用户相关路由
func userRoutes(group *gin.RouterGroup, ctrl *controller.UserController) {
	users := group.Group("/users")
	{
		users.GET("", ctrl.GetUsers)
		users.GET("/:id", ctrl.GetUserByID)
		users.POST("", ctrl.CreateUser)
		users.PUT("/:id", ctrl.UpdateUser)
		users.DELETE("/:id", ctrl.DeleteUser)
	}
}

// departmentRoutes 部门相关路由
func departmentRoutes(group *gin.RouterGroup, ctrl *controller.DepartmentController) {
	departments := group.Group("/departments")
	{
		departments.GET("", ctrl.GetDepartments)
		departments.GET("/:id", ctrl.GetDepartmentByID)
		departments.POST("", ctrl.CreateDepartment)
		departments.PUT("/:id", ctrl.UpdateDepartment)
		departments.DELETE("/:id", ctrl.DeleteDepartment)
	}
}

// roleRoutes 角色相关路由
func roleRoutes(group *gin.RouterGroup, ctrl *controller.RoleController) {
	roles := group.Group("/roles")
	{
		roles.GET("", ctrl.GetRoles)
		roles.GET("/:id", ctrl.GetRoleByID)
		roles.POST("", ctrl.CreateRole)
		roles.PUT("/:id", ctrl.UpdateRole)
		roles.DELETE("/:id", ctrl.DeleteRole)
	}
}

// permissionRoutes 权限相关路由
func permissionRoutes(group *gin.RouterGroup, ctrl *controller.PermissionController) {
	permissions := group.Group("/permissions")
	{
		permissions.GET("", ctrl.GetPermissions)
		permissions.GET("/:id", ctrl.GetPermissionByID)
		permissions.POST("", ctrl.CreatePermission)
		permissions.PUT("/:id", ctrl.UpdatePermission)
		permissions.DELETE("/:id", ctrl.DeletePermission)
	}
}

// clinkRoutes 天润相关路由
func clinkRoutes(group *gin.RouterGroup, ctrl *controller.ClinkController) {
	clinkcc := group.Group("/clinkcc")
	{
		clinkcc.POST("/authToken", ctrl.GetAuthToken)
		clinkcc.POST("/agentToken", ctrl.GetAgentToken)
	}
}
