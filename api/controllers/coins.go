package controllers

import (
	"encoding/json"
	"mh_playlet_server/core/playlet"
	"mh_playlet_server/core/playlet/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CoinsController struct {
	service        *playlet.CoinsService
	userService    *playlet.UserService
	playletService *playlet.PlayletService
}

func NewCoinsController(service *playlet.CoinsService, userService *playlet.UserService, playletService *playlet.PlayletService) *CoinsController {
	return &CoinsController{
		service,
		userService,
		playletService,
	}
}

func (c *CoinsController) GetOwnCoinsList(ctx *gin.Context) {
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

	var coins []models.GoldCoinsDetail

	coins, err = c.service.GetOwnCoinsList(ctx, &m)

	var res models.PageResult = models.PageResult{
		Result:  coins,
		PageNum: int64(m["pageNum"].(float64)),
		PageId:  int64(m["pageId"].(float64)),
	}

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: res, Msg: "成功"})
	}
}

func (c *CoinsController) ExchangeMoneyDetail(ctx *gin.Context) {

	var coinsMondy []models.GoldCoinsMoney
	var err error
	coinsMondy, err = c.service.ExchangeMoneyDetail(ctx)

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: coinsMondy, Msg: "成功"})
	}
}

func (c *CoinsController) Withdrawal(ctx *gin.Context) {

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

	err = c.service.Withdrawal(ctx, &m)

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: "", Msg: "成功"})
	}
}

func (c *CoinsController) AddCoins(ctx *gin.Context) {

	userStr := ctx.Request.Header.Get("user")

	if userStr == "" {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}
	var user models.User
	var userService models.User

	err := json.Unmarshal([]byte(userStr), &user)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户获取失败"})
		return
	}

	userService, err = c.userService.UserDetail(ctx, user.UserId)

	if err != nil && userService.User != user.User {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: "用户校验失败"})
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
	m["goldCoins"] = userService.GoldCoins
	m["adsCoins"] = userService.AdsCoins
	m["withdrawalFrequency"] = userService.WithdrawalFrequency
	m["todayRecord"] = userService.TodayRecord
	m["getTwoPrize"] = userService.GetTwoPrize
	m["allCoins"] = userService.AllCoins
	m["updatedTime"] = time.Now().Format("2006-01-02 15:04:05")

	if m["playletUnlock"] != nil && m["playletNum"] != nil && m["playletUnlock"] != "0" && m["playletNum"] != "0" {
		err = c.playletService.SetUserPlayletChapter(ctx, &m)
		if err != nil {
			ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
			return
		}
	}

	var money int64
	err, money = c.service.AddCoins(ctx, &m)

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: map[string]int64{"money": money}, Msg: "成功"})
	}
}

func (c *CoinsController) SetPrize(ctx *gin.Context) {
	// userIdStr := ctx.Query("userId") // 获取名为 "param1" 的参数,

	userId, err := strconv.ParseInt(ctx.Query("userId"), 10, 64)
	if err != nil || userId == 0 {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return

	}
	ads, err1 := strconv.ParseInt(ctx.Query("ads"), 10, 64)
	if err1 != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	userService, err := c.userService.UserDetail(ctx, userId)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return

	}
	var getTwoPrize models.GetTwoPrize
	if ads == 1 {
		getTwoPrize = models.GetTwoPrize{
			Ads:  2,
			Once: 0,
		}
	} else {
		getTwoPrize = models.GetTwoPrize{
			Ads:  userService.GetTwoPrize.Ads,
			Once: 2,
		}
	}

	getTwoPrizeByte, err := json.Marshal(getTwoPrize)
	err = c.service.SetPrize(ctx, string(getTwoPrizeByte), userId)

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: "", Msg: "成功"})
	}
}
func (c *CoinsController) GetCoins(ctx *gin.Context) {
	err, coinType := c.service.GetCoins(ctx)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK, Data: coinType, Msg: "成功"})
	}
}
