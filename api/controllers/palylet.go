package controllers

import (
	"encoding/json"
	"log"
	"mh_playlet_server/core/playlet"
	"mh_playlet_server/core/playlet/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PlayletController struct {
	service     *playlet.PlayletService
	userService *playlet.UserService
}

func NewPlayletController(service *playlet.PlayletService, userService *playlet.UserService) *PlayletController {
	return &PlayletController{
		service,
		userService,
	}
}
func (c *PlayletController) PlayletDetail(ctx *gin.Context) {
	var playlets []models.Playlet
	var err error

	playlets, err = c.service.PlayletDetail(ctx)

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: playlets, Msg: "成功"})
	}
}

func (c *PlayletController) PlayletChapterDetail(ctx *gin.Context) {
	data, err := ctx.GetRawData()
	if err != nil {
		log.Println("Error parsing JSON1:", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}

	var m map[string]interface{}
	err = json.Unmarshal(data, &m)
	m["userId"] = -1

	if err != nil {
		log.Println("Error parsing JSON2:", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "获取参数失败"})
		return
	}

	userStr := ctx.Request.Header.Get("user")

	if userStr != "" {
		var user models.User
		err := json.Unmarshal([]byte(userStr), &user)
		if err != nil {
			log.Println("Error parsing JSON:3", err)
			ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
			return
		}
		m["userId"] = user.UserId

	}

	var playletChapters []models.PlayletChapter

	playletChapters, err = c.service.PlayletChapterDetail(ctx, &m)

	if err != nil {
		log.Println("Error parsing JSON:4", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		log.Println("Error parsing JSON:成功")
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: playletChapters, Msg: "成功"})
	}
}

func (c *PlayletController) GetUserPlayletChapter(ctx *gin.Context) {

	userStr := ctx.Request.Header.Get("user")

	if userStr == "" {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}
	var user models.User
	err := json.Unmarshal([]byte(userStr), &user)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}

	data, err1 := ctx.GetRawData()
	if err1 != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "获取参数失败"})
		return
	}
	var m map[string]interface{}
	err = json.Unmarshal(data, &m)
	m["userId"] = user.UserId

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "获取参数失败"})
		return
	}

	var playletUser models.PlayletUser

	playletUser, err = c.service.GetUserPlayletChapter(ctx, &m)
	if err != nil {
		log.Println("Error parsing JSON:", err)
		return
	}
	if playletUser.Id == 0 {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: playletUser, Msg: "成功"})
		return
	}

	var nowMap map[int64]string
	err = json.Unmarshal([]byte(playletUser.PlayletUnlock), &nowMap)
	if err != nil {
		log.Println("Error parsing JSON:", err)
		return
	}
	playletIdInt := int64(m["playletId"].(float64))
	playletUser.PlayletUnlock = nowMap[playletIdInt]

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: playletUser, Msg: "成功"})
	}
}

func (c *PlayletController) SetUserPlayletChapter(ctx *gin.Context) {

	userStr := ctx.Request.Header.Get("user")

	if userStr == "" {
		log.Println("Error parsing JSON:", "用户获取失败")
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}
	var user models.User
	var userService models.User

	err := json.Unmarshal([]byte(userStr), &user)
	if err != nil {
		log.Println("Error parsing JSON1:", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}

	userService, err = c.userService.UserDetail(ctx, user.UserId)

	if err != nil && userService.User != user.User {
		log.Println("Error parsing JSON2:", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户校验失败"})
		return
	}

	data, err1 := ctx.GetRawData()

	if err1 != nil {
		log.Println("Error parsing JSON3:", err1)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "获取参数失败"})
		return
	}

	var m map[string]interface{}
	err = json.Unmarshal(data, &m)
	m["userId"] = user.UserId

	if err != nil {
		log.Println("Error parsing JSON3:", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "获取参数失败"})
		return
	}

	err = c.service.SetUserPlayletChapter(ctx, &m)

	if err != nil {
		log.Println("Error parsing JSON4:", err)
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		log.Println("Error parsing  成功")
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: "", Msg: "成功"})
	}
}
