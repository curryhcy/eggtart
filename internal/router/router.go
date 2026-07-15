package router

import (
	"eggtart-backend/internal/controller"
	"eggtart-backend/internal/middleware"
	"eggtart-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRouter 初始化路由
//
//nolint:maintidx // 路由集中注册，豁免可维护性指数扫描
func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	// 添加健康检查
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})
	r.HEAD("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// 全局中间件
	r.Use(
		middleware.Cors(),
		logger.FullLogger(true, true),
	)

	// 初始化控制器
	authCtrl := controller.NewAuthController()
	userCtrl := controller.NewUserController()
	departmentCtrl := controller.NewDepartmentController()
	roleCtrl := controller.NewRoleController()
	permissionCtrl := controller.NewPermissionController()
	clinkCtrl := controller.NewClinkController()
	tiTaskCtrl := controller.NewTaskCallController()
	milkTeaCtrl := controller.NewMilkTeaController()
	workbenchCtrl := controller.NewWorkbenchController()
	operationEffectivenessCtrl := controller.NewOperationEffectivenessController()
	serviceSummaryTemplateFieldCtrl := controller.NewServiceSummaryController()
	ticketCtrl := controller.NewTicketController()
	ticketMonitorCtrl := controller.NewTicketMonitorController()
	ticketRecordCtrl := controller.NewTicketRecordController()
	ticketAttachmentCtrl := controller.NewTicketAttachmentController()
	ticketDictCtrl := controller.NewTicketDictController()
	dictCtrl := controller.NewDictController()
	operationLogCtrl := controller.NewOperationLogController()
	agentProfileCtrl := controller.NewAgentProfileController()
	departmentSettlementPolicyCtrl := controller.NewDepartmentSettlementPolicyController()
	commonCtrl := controller.NewCommonController()
	internalMessageCtrl := controller.NewInternalMessageController()
	customerServiceRuleCtrl := controller.NewCustomerServiceRuleController()
	slaRuleCtrl := controller.NewSlaRuleController()
	publicOpinionArticleCtrl := controller.NewPublicOpinionArticleController()
	llmRiskAlertCtrl := controller.NewLLMRiskAlertController()
	abnormalLoginIPCtrl := controller.NewAbnormalLoginIPController()
	callAutoCtrl := controller.NewCallAutoController()

	// API 路由组
	api := r.Group("/api")

	// 公开路由（无需认证）
	public := api.Group("/v1")
	{
		public.POST("/login", authCtrl.Login)
		public.POST("/register", authCtrl.Register)
		public.GET("/qrcode", commonCtrl.QRCode)
		public.GET("/qrcode/scan-status", commonCtrl.QRCodeScanStatus)
		public.POST("/face/verify", commonCtrl.FaceVerify)
		public.POST("/face/verify-by-email", commonCtrl.FaceVerifyByEmail)
		public.GET("/face/check-email", commonCtrl.CheckEmailExists)
		public.POST("/tiCallBack", tiTaskCtrl.TiCallBack)
		public.POST("/callAutoCallBack", callAutoCtrl.OpenCallAutoCallback)
		public.POST("/tiRealtimeTranscribeCallBack", tiTaskCtrl.TiRealtimeTranscribeCallBack)
		public.POST("/llm_analysis", tiTaskCtrl.LLMAnalysis)
		public.POST("/internalMessage/notifyByMainId", internalMessageCtrl.OpenNotifyByMainID)
		public.POST("/publicOpinion/article/receive", publicOpinionArticleCtrl.Receive)
		public.POST("/tiChildCallBack", tiTaskCtrl.TiChildCallBack)
		//来电推送回调
		public.POST("/inComingCallBack", tiTaskCtrl.InComingCallBack)
		public.GET("/inComingCallBack/numberTrunk", tiTaskCtrl.GetIncomingCallNumberTrunkByMainID)
		//
		public.GET("/milktea/menu", milkTeaCtrl.ListMenu)
	}

	// 受保护路由（需要认证）
	protected := api.Group("/v1")
	protected.Use(
		middleware.AuthMiddleware(),
		middleware.OperationLogContext(),
	)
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

		// 测试路由
		testRouters(protected, clinkCtrl, tiTaskCtrl)

		// 天润任务
		tiTaskCtrlRoutes(protected, tiTaskCtrl)

		callRoutes(protected, tiTaskCtrl, clinkCtrl)

		// 呼损
		taskCallLossRoutes(protected, tiTaskCtrl)

		// Call Auto（预留）
		callAutoRoutes(protected, callAutoCtrl, workbenchCtrl)

		// 奶茶下单（需登录）
		milkteaRoutes(protected, milkTeaCtrl)

		// 工作台相关路由
		workbenchRoutes(protected, workbenchCtrl)

		//关联关系路由
		callPhoneAssociationRoutes(protected, workbenchCtrl)

		// 坐席运营效能
		operationEffectivenessRoutes(protected, operationEffectivenessCtrl)

		// 服务总结模板字段管理
		serviceSummaryTemplateFieldRoutes(protected, serviceSummaryTemplateFieldCtrl)

		// 工单管理
		ticketRoutes(protected, ticketCtrl)
		ticketMonitorRoutes(protected, ticketMonitorCtrl)

		// 工单记录管理
		ticketRecordRoutes(protected, ticketRecordCtrl)

		// 工单附件管理
		ticketAttachmentRoutes(protected, ticketAttachmentCtrl)

		// 工单字典管理
		ticketDictRoutes(protected, ticketDictCtrl)

		// 通用接口
		commonRoutes(protected, commonCtrl)

		// 字典管理
		dictRoutes(protected, dictCtrl)

		// 操作日志管理
		operationLogRoutes(protected, operationLogCtrl)

		// 坐席档案管理
		agentProfileRoutes(protected, agentProfileCtrl)

		// 站内信轮询
		internalMessageRoutes(protected, internalMessageCtrl)

		// 工单自动分单规则
		customerServiceRuleRoutes(protected, customerServiceRuleCtrl)

		// SLA 规则配置
		slaRuleRoutes(protected, slaRuleCtrl)

		// 部门结算策略
		departmentSettlementPolicyRoutes(protected, departmentSettlementPolicyCtrl)

		// LLM 外溢风险预警
		llmRiskAlertRoutes(protected, llmRiskAlertCtrl)

		// 异常登录 IP 记录
		protected.GET("/abnormal-login-ips", abnormalLoginIPCtrl.List)
	}

	return r
}

func llmRiskAlertRoutes(group *gin.RouterGroup, ctrl *controller.LLMRiskAlertController) {
	alerts := group.Group("/llm-risk-alerts")
	{
		alerts.GET("", ctrl.List)
	}
}

func departmentSettlementPolicyRoutes(group *gin.RouterGroup, ctrl *controller.DepartmentSettlementPolicyController) {
	policy := group.Group("/departmentSettlementPolicy")
	{
		policy.GET("", ctrl.List)
		policy.GET("/:id", ctrl.Detail)
		policy.POST("", ctrl.Create)
		policy.PUT("/:id", ctrl.Update)
		policy.DELETE("/:id", ctrl.Delete)
		policy.GET("/:id/logs", ctrl.ListLogs)
	}
}

func tiTaskCtrlRoutes(protected *gin.RouterGroup, taskCall *controller.TaskCallController) {
	taskCalls := protected.Group("/taskCall")
	{
		taskCalls.POST("/addTaskCall", taskCall.AddTaskCall)
		// 根据 cno 轮询最新通话的实时转写记录（前端每秒轮询）
		taskCalls.GET("/realtimeTranscribe", taskCall.GetRealtimeTranscribeByCno)
		taskCalls.POST("/realtimeTranscribe/raw/cleanup", taskCall.StartRealtimeTranscribeRawCleanup)
		taskCalls.POST("/realtimeTranscribe/raw/cleanup/stop", taskCall.StopRealtimeTranscribeRawCleanup)
		taskCalls.GET("/realtimeTranscribe/raw/cleanup/status", taskCall.GetRealtimeTranscribeRawCleanupStatus)
	}

	protected.POST("/llm_analysis/hit", taskCall.SaveLLMAnalysisHitResult)
}

func taskCallLossRoutes(protected *gin.RouterGroup, taskCall *controller.TaskCallController) {
	loss := protected.Group("/taskCallLoss")
	{
		loss.POST("/details", taskCall.GetCallLossDetailList)
		loss.POST("/myDetails", taskCall.GetMyCallLossDetailList)
		loss.POST("/assign", taskCall.AssignCallLossDetails)
	}
}

func callRoutes(group *gin.RouterGroup, taskCall *controller.TaskCallController, clinkCtrl *controller.ClinkController) {
	incoming := group.Group("/inComingCallBack")
	{
		incoming.GET("/callDetail", taskCall.GetCallDetailFromClinkByMainID)
		incoming.POST("/listCdrIbAgent", clinkCtrl.ListCdrIbAgent)
	}

	outgoing := group.Group("/outGoingCallBack")
	{
		outgoing.GET("/callDetail", taskCall.GetOutboundCallDetailFromClinkByMainID)
	}
}

// callAutoRoutes Call Auto 相关路由
func callAutoRoutes(group *gin.RouterGroup, ctrl *controller.CallAutoController, workbenchCtrl *controller.WorkbenchController) {
	callAutoGroup := group.Group("/callAuto")
	callAutoGroup.POST("/startAutoTask", ctrl.StartAutoTask)
	callAutoGroup.POST("/stopAutoTask", ctrl.StopAutoTask)
	callAutoGroup.POST("/pauseAutoTask", ctrl.PauseAutoTask)
	callAutoGroup.POST("/importAutoTaskFileTel", ctrl.ImportAutoTaskFileTel)
	callAutoGroup.GET("/taskFile", ctrl.GetAutoTaskFile)
	callAutoGroup.GET("/autoCallPhoneList", workbenchCtrl.GetAutoCallPhoneList)
}

// userRoutes 用户相关路由
func userRoutes(group *gin.RouterGroup, ctrl *controller.UserController) {
	users := group.Group("/users")
	{
		users.GET("", ctrl.GetUsers)
		users.GET("/simple", ctrl.GetUserSimpleList)
		users.GET("/seatLevels", ctrl.ListSeatLevels)
		users.GET("/groupByQno", ctrl.GetUsersGroupByQno)
		users.POST("/groupByDepartment", ctrl.GetUsersGroupByDepartment)
		users.POST("/byDepartment", ctrl.GetUsersByDepartment)
		users.GET("/departments", ctrl.GetDepartmentsForUsers)
		users.GET("/seatLevel", ctrl.GetMySeatLevel)
		users.GET("/search", ctrl.Search)
		users.GET("/searchSeats", ctrl.SearchSeats)
		users.POST("/export", ctrl.ExportUsers)
		users.GET("/:id", ctrl.GetUserByID)
		users.POST("", ctrl.CreateUser)
		users.POST("/batch-import", ctrl.BatchImportUsers)
		users.POST("/batch-import-seat-level", ctrl.BatchImportSeatLevel)
		users.PUT("/:id", ctrl.UpdateUser)
		users.DELETE("/:id", ctrl.DeleteUser)
		users.GET("/:id/resetPassword", ctrl.ResetPassword)
		users.POST("/:id/toggleTeamLeader", ctrl.ToggleTeamLeader)
	}
}

// departmentRoutes 部门相关路由
func departmentRoutes(group *gin.RouterGroup, ctrl *controller.DepartmentController) {
	departments := group.Group("/departments")
	{
		departments.GET("", ctrl.GetDepartments)
		departments.GET("/:id", ctrl.GetDepartmentByID)
		departments.GET("/:id/login-ips", ctrl.GetDepartmentLoginIPs)
		departments.POST("", ctrl.CreateDepartment)
		departments.PUT("/:id", ctrl.UpdateDepartment)
		departments.PUT("/:id/login-ips", ctrl.UpdateDepartmentLoginIPs)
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
		clinkcc.POST("/transferToIdleManager", ctrl.TransferToIdleManager)
		clinkcc.GET("/listQueues", ctrl.ListQueues)
		clinkcc.GET("/listIvrNodes", ctrl.ListIVRNodes)
		clinkcc.POST("/queueStatus", ctrl.GetQueueStatus)
		clinkcc.GET("/queueIdleCount", ctrl.GetQueueIdleCount)
		clinkcc.POST("/statNewQueue", ctrl.GetStatNewQueue)
		clinkcc.POST("/statClient", ctrl.GetStatClient)
		//暂时不予使用
		clinkcc.POST("/statClientStatus", ctrl.GetStatClientStatus)
		clinkcc.POST("/agentStatus", ctrl.GetAgentStatus)
		clinkcc.POST("/agentStatusRaw", ctrl.GetAgentStatusRaw)
		//人力看板
		clinkcc.GET("/agentStatusDetail", ctrl.GetAgentStatusDetail)
		clinkcc.POST("/agentStatusDetailV2", ctrl.GetAgentStatusDetailV2)

		clinkcc.GET("/listCdrOb", ctrl.ListCdrOb)
	}
}

func testRouters(group *gin.RouterGroup, ctrl *controller.ClinkController, taskCallCtrl *controller.TaskCallController) {
	t := group.Group("/test")
	{
		t.GET("/detailCdrIntelligentAgent", ctrl.GetDetailCdrIntelligentAgent)
		t.POST("/triggerOutboundFailSMS", ctrl.TriggerOutboundFailSMSTest)
		t.POST("/latestSmsSignature", ctrl.GetLatestSMSSignatureTest)
		t.POST("/retryUploadFailedRecordings", taskCallCtrl.RetryUploadFailedRecordings)
	}
}

// milkteaRoutes 奶茶相关路由
func milkteaRoutes(group *gin.RouterGroup, ctrl *controller.MilkTeaController) {
	m := group.Group("/milktea")
	{
		m.POST("/order", ctrl.PlaceOrder)
		m.POST("/eggtart/unsign_by_phone", ctrl.UnsignByPhone)
		m.POST("/zhichi/get_call_records_by_phone", ctrl.GetCallRecordsByPhone)
		m.POST("/quality_inspection/call_transcript/detail", ctrl.GetCallTranscriptDetail)
	}
}

// workbenchRoutes 工作台相关路由
func workbenchRoutes(group *gin.RouterGroup, ctrl *controller.WorkbenchController) {
	workbench := group.Group("/workbench")
	{
		workbench.POST("/customerInfo", ctrl.GetCustomerInfo)
		workbench.POST("/callPhoneByRealPhone", ctrl.GetCallPhoneByRealPhone)
		workbench.POST("/customerInfolist", ctrl.GetCustomerInfoList)
		workbench.POST("/customerRiskV2", ctrl.GetCustomerRiskV2)
		workbench.POST("/addRisk", ctrl.AddRisk)
		workbench.POST("/allCalls", ctrl.GetAllCalls)
		workbench.POST("/allCalls_v2", ctrl.GetAllCallsV2)
		workbench.POST("/callFavorite/operate", ctrl.OperateCallFavorite)
		workbench.POST("/callFavorite/list", ctrl.GetCallFavoriteList)
		workbench.POST("/callDataPage", ctrl.GetCallDataPage)
		workbench.POST("/callDataPage/export", ctrl.ExportCallDataPage)
		workbench.POST("/paymentOrders", ctrl.GetPaymentOrders)
		workbench.POST("/session/init", ctrl.InitSessionWithPaymentOrders)
		workbench.POST("/insurancePolicies", ctrl.GetInsurancePolicies)
		workbench.POST("/industryQuery", ctrl.GetIndustryByPhone)
		workbench.POST("/callHistory", ctrl.GetCallHistoryByParam)
		workbench.POST("/recordFileUrl", ctrl.GetRecordURLByMainID)
		workbench.POST("/callDetail", ctrl.GetCallDetailByMainID)
		workbench.POST("/upgradeTicket", ctrl.CreateUpgradeTicket)
		workbench.POST("/customerSmsRecords", ctrl.GetCustomerSMSRecords)
		workbench.POST("/insuranceBlockUserSave", ctrl.SaveInsuranceBlockUser)
		workbench.POST("/smsQuerySign", ctrl.GetSMSQuerySign)
		workbench.POST("/smsSignOptions", ctrl.GetSMSSignOptions)
		workbench.POST("/smsTemplateSelf", ctrl.GetSMSTemplateSelfIndex)
		workbench.POST("/smsInsurancePlaceholderQuery", ctrl.GetSMSInsurancePlaceholderQuery)
		workbench.POST("/smsInsuranceSend", ctrl.GetSMSInsuranceSend)
		workbench.POST("/smsSendExist", ctrl.GetSMSSendExist)
		workbench.POST("/smsSendBatchSave", ctrl.SaveSmsSendBatch)
		workbench.POST("/callPhoneAssociation", ctrl.SaveCallPhoneAssociation)
		workbench.POST("/callPhoneAssociation/query", ctrl.QueryCallPhoneAssociation)
		workbench.POST("/inboundCount", ctrl.InboundCount)
		workbench.POST("/inboundCount/detail", ctrl.CountInboundCalls)
		workbench.POST("/latestPendingMainId", ctrl.GetLatestPendingMainID)
		workbench.POST("/insuranceSignature", ctrl.GetInsuranceSignature)
		workbench.POST("/latestInsuranceSignature", ctrl.GetLatestInsuranceSignature)
		workbench.GET("/incomingCallTrunkList", ctrl.GetIncomingCallTrunkList)
		workbench.GET("/eggtartAiStream", ctrl.GetEggtartAIStream)
		workbench.POST("/gigiDynamicConfig/index", ctrl.GetGigiDynamicConfigGetPage)
	}
}

func callPhoneAssociationRoutes(group *gin.RouterGroup, ctrl *controller.WorkbenchController) {
	ass := group.Group("/callPhoneAssociation")
	ass.POST("/upsert", ctrl.UpsertCallPhoneAssociation)
	ass.POST("/queryAll", ctrl.QueryCallPhoneAssociationAll)
}

func operationEffectivenessRoutes(group *gin.RouterGroup, ctrl *controller.OperationEffectivenessController) {
	op := group.Group("/operationEffectiveness")
	{
		op.POST("/today", ctrl.GetToday)
		op.POST("/rankings", ctrl.GetRanking)
		op.POST("/userCaliberMetrics", ctrl.GetUserCaliberMetrics)

		// v2 接口
		op.POST("/v2/today", ctrl.GetTodayV2)
		op.POST("/v2/rankings", ctrl.GetRankingV2)
		op.POST("/v2/userCaliberMetrics", ctrl.GetUserCaliberMetricsV2)
		op.POST("/callConnectRate", ctrl.GetCallConnectRate)
		op.POST("/complaintInfo/list", ctrl.GetComplaintInfoList)
		op.POST("/complaintInfo/page", ctrl.GetComplaintInfoPage)
		op.POST("/departmentReport", ctrl.GetDepartmentReport)
		op.POST("/departmentReport/export", ctrl.ExportDepartmentReport)
		op.POST("/seatReport", ctrl.GetSeatReport)
		op.POST("/seatReport/export", ctrl.ExportSeatReport)
	}
}

func serviceSummaryTemplateFieldRoutes(group *gin.RouterGroup, ctrl *controller.ServiceSummaryController) {
	fields := group.Group("/serviceSummary")
	{
		fields.GET("/templateFields", ctrl.GetServiceSummaryTemplateFields)
		fields.PUT("/templateFields/status", ctrl.UpdateServiceSummaryTemplateFieldStatus)
		fields.DELETE("/templateFields/:id", ctrl.DeleteServiceSummaryTemplateField)
		fields.GET("/templateFields/:id", ctrl.GetServiceSummaryTemplateFieldByID)
		fields.POST("/templateFields", ctrl.CreateServiceSummaryTemplateField)
		fields.PUT("/templateFields/:id", ctrl.UpdateServiceSummaryTemplateField)

		fields.GET("/templates/options", ctrl.GetServiceSummaryTemplateOptions)
		fields.GET("/templates/:id", ctrl.GetServiceSummaryTemplateByID)
		fields.GET("/templates", ctrl.GetServiceSummaryTemplateList)
		fields.PUT("/templates/status", ctrl.UpdateServiceSummaryTemplateStatus)
		fields.DELETE("/templates/:id", ctrl.DeleteServiceSummaryTemplate)
		fields.POST("/templates", ctrl.CreateServiceSummaryTemplate)
		fields.PUT("/templates/:id", ctrl.UpdateServiceSummaryTemplate)

		// 服务总结记录
		fields.POST("/summaries", ctrl.SaveTaskCallServiceSummary)
		fields.GET("/summaries/:mainId", ctrl.GetLatestTaskCallServiceSummaryByMainID)
	}
}

// ticketMonitorRoutes 工单监控看板路由
func ticketMonitorRoutes(group *gin.RouterGroup, ctrl *controller.TicketMonitorController) {
	monitor := group.Group("/ticket/monitor")
	{
		monitor.GET("/dashboard", ctrl.GetDashboard)
		monitor.GET("/agents", ctrl.ListAgents)
	}
}

// ticketRoutes 工单相关路由
func ticketRoutes(group *gin.RouterGroup, ctrl *controller.TicketController) {
	ticket := group.Group("/ticket")
	{
		// 工单管理
		ticket.POST("/create", ctrl.Create)
		ticket.GET("/checkExist", ctrl.CheckExist)
		ticket.GET("/list", ctrl.List)
		ticket.GET("/list/export", ctrl.Export)
		ticket.GET("/detail", ctrl.Detail)
		ticket.GET("/detailByMainID", ctrl.DetailByMainID)
		ticket.POST("/update", ctrl.Update)
		ticket.POST("/handover", ctrl.Handover)
		ticket.POST("/activate", ctrl.Activate)
		ticket.POST("/close", ctrl.Close)
		ticket.POST("/suspend", ctrl.Suspend)
		ticket.POST("/unsuspend", ctrl.Unsuspend)
		ticket.POST("/resume", ctrl.Resume)
		ticket.POST("/appendFeedback", ctrl.AppendFeedback)
		ticket.POST("/link", ctrl.Link)
		ticket.POST("/unlink", ctrl.Unlink)
		ticket.POST("/collect", ctrl.CollectOperate)
		// 在link搜索手机号/身份证号保单的时候复用 workbench/insurancePolicies 接口，不做区分功能一致，只是请求参数不同
		ticket.POST("/urge", ctrl.Urge)

		// 分配管理
		ticket.POST("/assign", ctrl.Assign)
		ticket.POST("/batchAssign", ctrl.BatchAssign)
		ticket.POST("/batchAssignV2", ctrl.BatchAssignV2)
		ticket.POST("/transfer", ctrl.Transfer)
		ticket.POST("/eggtartReply", ctrl.EggtartTicketReply)
	}
}

// ticketDictRoutes 工单字典管理路由
func ticketDictRoutes(group *gin.RouterGroup, ctrl *controller.TicketDictController) {
	dict := group.Group("/ticket/dict")
	{
		dict.GET("/list", middleware.PermissionMiddleware("ticket_dict_view"), ctrl.List)
		dict.GET("/formOptions", ctrl.FormOptions)
		dict.GET("/filterOptions", ctrl.FilterOptions)

		edit := dict.Group("", middleware.PermissionMiddleware("ticket_dict_edit"))
		{
			edit.POST("/category/create", ctrl.CreateCategory)
			edit.POST("/category/update", ctrl.UpdateCategory)
			edit.POST("/category/status", ctrl.ChangeCategoryStatus)
			edit.POST("/category/reorder", ctrl.ReorderCategory)
			edit.POST("/complaintSource/create", ctrl.CreateComplaintSource)
			edit.POST("/complaintSource/update", ctrl.UpdateComplaintSource)
			edit.POST("/complaintSource/status", ctrl.ChangeComplaintSourceStatus)
			edit.POST("/complaintSource/reorder", ctrl.ReorderComplaintSource)
		}
	}
}

// customerServiceRuleRoutes 工单自动分单规则
func customerServiceRuleRoutes(group *gin.RouterGroup, ctrl *controller.CustomerServiceRuleController) {
	rule := group.Group("/ticket/dispatchRule")
	{
		rule.GET("/list", ctrl.List)
		rule.GET("/detail", ctrl.Detail)
		rule.POST("/create", ctrl.Create)
		rule.POST("/update", ctrl.Update)
		rule.POST("/changeStatus", ctrl.ChangeStatus)
		rule.POST("/delete", ctrl.Delete)
		rule.POST("/copy", ctrl.Copy)
		rule.POST("/priority", ctrl.UpdatePriority)
		rule.POST("/batchEnable", ctrl.BatchEnable)
		rule.POST("/batchDisable", ctrl.BatchDisable)
		rule.POST("/batchDelete", ctrl.BatchDelete)
		rule.GET("/users", ctrl.DispatchUsers)
	}
}

// slaRuleRoutes SLA 规则配置
func slaRuleRoutes(group *gin.RouterGroup, ctrl *controller.SlaRuleController) {
	rule := group.Group("/sla/rule")
	{
		rule.GET("/list", ctrl.List)
		rule.GET("/detail", ctrl.Detail)
		rule.POST("/create", ctrl.Create)
		rule.POST("/update", ctrl.Update)
		rule.POST("/changeStatus", ctrl.ChangeStatus)
		rule.POST("/priority", ctrl.SwapPriority)
		rule.GET("/conditionOptions", ctrl.ConditionOptions)
	}
}

// ticketRecordRoutes 工单记录相关路由
func ticketRecordRoutes(group *gin.RouterGroup, ctrl *controller.TicketRecordController) {
	record := group.Group("/ticket/record")
	{
		record.POST("/create", ctrl.Create)
		record.GET("/list", ctrl.List)
		record.POST("/update", ctrl.Update)
		record.POST("/delete", ctrl.Delete)
	}
}

// ticketAttachmentRoutes 工单附件相关路由
func ticketAttachmentRoutes(group *gin.RouterGroup, ctrl *controller.TicketAttachmentController) {
	attachment := group.Group("/ticket/attachment")
	{
		attachment.POST("/upload", ctrl.Upload)
		attachment.POST("/batchUpload", ctrl.BatchUpload)
		attachment.POST("/list", ctrl.List)
		attachment.POST("/delete", ctrl.Delete)
	}
}

// commonRoutes 通用接口路由
func commonRoutes(group *gin.RouterGroup, ctrl *controller.CommonController) {
	common := group.Group("/common")
	{
		common.POST("/file/upload", ctrl.UploadFile)
		common.POST("/face/erase", ctrl.EraseUserFacePhoto)
	}
}

// dictRoutes 字典相关路由
func dictRoutes(group *gin.RouterGroup, ctrl *controller.DictController) {
	dict := group.Group("/dict")
	{
		dict.GET("/typeList", ctrl.TypeList)
		dict.GET("/data", ctrl.Data)
		dict.GET("/cascade", ctrl.Cascade)
	}
}

// operationLogRoutes 操作日志相关路由
func operationLogRoutes(group *gin.RouterGroup, ctrl *controller.OperationLogController) {
	log := group.Group("/operationLog")
	{
		log.GET("/list", ctrl.List)
		log.GET("/detail", ctrl.Detail)
		log.GET("/ticket", ctrl.ListByTicket)
		log.GET("/ticketLogs", ctrl.ListTicketLogs)
	}
}

// agentProfileRoutes 坐席档案相关路由
func agentProfileRoutes(group *gin.RouterGroup, ctrl *controller.AgentProfileController) {
	profile := group.Group("/agent-profile")
	{
		// 获取坐席档案（根据user_id查询）
		profile.GET("", ctrl.GetByUserID)
		// 获取坐席档案列表
		profile.GET("/list", ctrl.List)
		// 更新坐席档案
		profile.PUT("", ctrl.CreateOrUpdate)
		// 批量更新坐席档案
		profile.PUT("/batch", ctrl.BatchUpdate)
		// 获取当前用户的坐席档案
		profile.GET("/me", ctrl.GetMyProfile)
		// 更新当前用户的坐席档案
		profile.PUT("/me", ctrl.UpdateMyProfile)
	}
}

// internalMessageRoutes 站内信轮询路由
func internalMessageRoutes(group *gin.RouterGroup, ctrl *controller.InternalMessageController) {
	im := group.Group("/internalMessage")
	{
		im.GET("/stream", ctrl.Stream)
		im.POST("/poll", ctrl.Poll)
		im.GET("/messages", ctrl.ListMessages)
		im.POST("/ack", ctrl.Ack)
		im.POST("/ackAll", ctrl.AckAll)
		im.POST("/mockBroadcast", ctrl.MockBroadcast)
		im.GET("/broadcastDepartments/tree", ctrl.GetBroadcastDepartmentTree)
		im.GET("/broadcastConfigs", ctrl.GetBroadcastConfigs)
		im.GET("/broadcastConfigs/:id", ctrl.GetBroadcastConfigByID)
		im.POST("/broadcastConfigs", ctrl.CreateBroadcastConfig)
		im.PUT("/broadcastConfigs/:id", ctrl.UpdateBroadcastConfig)
		im.PUT("/broadcastConfigs/:id/status", ctrl.UpdateBroadcastConfigStatus)
		im.DELETE("/broadcastConfigs/:id", ctrl.DeleteBroadcastConfig)
	}
}
