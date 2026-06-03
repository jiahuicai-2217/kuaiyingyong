package controllers

import (
	"encoding/json"
	"log"
	"mh_playlet_server/core/playlet"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/utils/constant"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	uuid "github.com/satori/go.uuid"
)

type UserController struct {
	service *playlet.UserService
}

func NewUserController(service *playlet.UserService) *UserController {
	return &UserController{
		service,
	}
}

func (c *UserController) UserDetail(ctx *gin.Context) {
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

	var users models.User

	users, err = c.service.UserDetail(ctx, user.UserId)

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: users, Msg: "成功"})
	}
}

func (c *UserController) UserAdd(ctx *gin.Context) {
	user := &models.User{}
	if err := ctx.ShouldBind(user); err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "参数解析失败"})
		return
	}
	if user.User == "" {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "添加获取用户信息失败"})
		return
	}

	var users models.User
	var err error

	users, err = c.service.UserAdd(ctx, user)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: users, Msg: "成功"})
	}
}

func (c *UserController) UserAdsSdk(ctx *gin.Context) {

	uuid := uuid.NewV4().String()
	sdkAll, coinType, err := c.service.UserAdsSdk(ctx)
	sdk := struct {
		SdkAll   []models.AdsPlatform         `json:"sdkAll"`
		CoinType map[string]map[int64][]int64 `json:"coinType"`
		Uuid     string                       `json:"uuid"`
	}{
		SdkAll:   sdkAll,
		CoinType: coinType,
		Uuid:     uuid,
	}
	sdk.CoinType = map[string]map[int64][]int64{
		"vedio": {0: {0, 0},
			1: {2000, 6000},
			2: {200, 200},
			3: {200, 200}},
		"banner": {0: {0, 0},
			1: {0, 0},
			2: {0, 0},
			3: {0, 0}},
		"insert": {0: {0, 0},
			1: {2000, 6000},
			2: {200, 200},
			3: {200, 200}},
	}
	userStr := ctx.Request.Header.Get("user")

	if userStr == "" {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}
	var user models.User
	err = json.Unmarshal([]byte(userStr), &user)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}

	var users models.User

	users, err = c.service.UserDetail(ctx, user.UserId)

	for _, sdkItem := range sdkAll {
		if sdkItem.Platform == "0" {

			if value, ok := sdkItem.AdsAll["vedio"]["eventType"]; ok {
				num, err := strconv.Atoi(value)
				if err != nil {
					log.Println("转换失败:", err)
					return
				}

				for index, sdkNum := range sdk.CoinType["vedio"][int64(num)] {
					if sdkNum+int64(users.TodayRecord.Coins) >= 10000 {
						sdk.CoinType["vedio"][int64(num)][index] = 0
					}
				}

			}

			if value, ok := sdkItem.AdsAll["insert"]["eventType"]; ok {
				num, err := strconv.Atoi(value)
				if err != nil {
					log.Println("转换失败:", err)
					return
				}
				for index, sdkNum := range sdk.CoinType["insert"][int64(num)] {
					if sdkNum+int64(users.TodayRecord.Coins) >= 10000 {
						sdk.CoinType["insert"][int64(num)][index] = 0
					}
				}
				if users.GetTwoPrize.Ads == 1 {
					sdk.CoinType["insert"][int64(num)][0] = 0
				}

			}
		}
	}

	if users.AllCoins > 150000 || users.TodayRecord.Coins >= 10000 {
		sdk.CoinType = constant.CoinTypeNo
	}
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: sdk, Msg: "成功"})
	}
}
