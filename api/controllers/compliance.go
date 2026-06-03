package controllers

import (
	"io"
	"mh_playlet_server/core/playlet"
	"mh_playlet_server/core/playlet/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ComplianceController struct {
	service *playlet.ComplianceService
}

func NewComplianceController(service *playlet.ComplianceService) *ComplianceController {
	return &ComplianceController{
		service,
	}
}

// 通用请求绑定函数
func bindQueryOrJSON(ctx *gin.Context, req interface{}) error {
	if err := ctx.ShouldBindQuery(req); err != nil {
		return err
	}
	if ctx.Request.ContentLength == 0 {
		return nil
	}
	if err := ctx.ShouldBindJSON(req); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// 查询当前设备的协议授权和青少年弹窗状态；快应用启动时优先调用
func (c *ComplianceController) Status(ctx *gin.Context) {
	req := &models.ComplianceStatusRequest{}
	if err := bindQueryOrJSON(ctx, req); err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "参数解析失败"})
		return
	}

	res, err := c.service.Status(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: res, Msg: "成功"})
	}
}

// 记录用户已同意用户协议与隐私政策；没有用户时会先创建/获取用户
func (c *ComplianceController) Agree(ctx *gin.Context) {
	req := &models.ComplianceAgreeRequest{}
	if err := bindQueryOrJSON(ctx, req); err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "参数解析失败"})
		return
	}

	res, err := c.service.Agree(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: res, Msg: "成功"})
	}
}
