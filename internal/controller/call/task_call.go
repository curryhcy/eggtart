package call

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TaskCallController struct {
	userService service.UserService
}

func NewTaskCallController() *TaskCallController {
	return &TaskCallController{
		userService: service.GetUserService(),
	}
}

func (c TaskCallController) AddTaskCall(ctx *gin.Context) {

	//taskID := ctx.Param("taskID")
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}

func (c TaskCallController) TiCallBack(context *gin.Context) {

}
