package controllers

import (
	"mh_playlet_server/core/playlet"
	"mh_playlet_server/core/playlet/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TeenController struct {
	service *playlet.TeenService
}

func NewTeenController(service *playlet.TeenService) *TeenController {
	return &TeenController{
		service,
	}
}

func (c *TeenController) PopupConfirm(ctx *gin.Context) {
	req := &models.TeenPopupConfirmRequest{}
	if err := bindQueryOrJSON(ctx, req); err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "参数解析失败"})
		return
	}

	res, err := c.service.ConfirmPopup(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: res, Msg: "成功"})
	}
}

func (c *TeenController) Enable(ctx *gin.Context) {
	req := &models.TeenEnableRequest{}
	if err := bindQueryOrJSON(ctx, req); err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "参数解析失败"})
		return
	}

	res, err := c.service.Enable(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: res, Msg: "成功"})
	}
}

func (c *TeenController) Disable(ctx *gin.Context) {
	req := &models.TeenDisableRequest{}
	if err := bindQueryOrJSON(ctx, req); err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "参数解析失败"})
		return
	}

	res, err := c.service.Disable(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: res, Msg: "成功"})
	}
}
