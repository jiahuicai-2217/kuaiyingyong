package controllers

import (
	"encoding/json"
	"mh_playlet_server/core/playlet"
	"mh_playlet_server/core/playlet/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type SaveDataController struct {
	service *playlet.SaveDataService
}

func NewSaveDataController(service *playlet.SaveDataService) *SaveDataController {
	return &SaveDataController{
		service,
	}
}

func (c *SaveDataController) Req(ctx *gin.Context) {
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

	ua := ctx.Request.Header.Get("User-Agent")
	xForwardedFor := ctx.Request.Header.Get("X-Forwarded-For")
	var publicIP string
	if xForwardedFor != "" {
		publicIP = strings.Split(xForwardedFor, ",")[0]
	}
	req := models.Req{}
	req.AndroidId = user.User
	queryParams := ctx.Request.URL.Query()
	osVersionCodeStr := queryParams.Get("osVersionCode")
	if osVersionCodeStr == "" {
		osVersionCodeStr = "0"
	}
	var osVersionCode int
	osVersionCode, err = strconv.Atoi(osVersionCodeStr)
	req.Id = queryParams.Get("id")
	req.Reqid = queryParams.Get("reqid")
	req.AppId = queryParams.Get("appId")
	req.PosId = queryParams.Get("posId")
	req.PosName = queryParams.Get("posName")
	req.EventType = queryParams.Get("eventType")
	req.PAppId = queryParams.Get("pAppId")
	req.PPosId = queryParams.Get("pPosId")
	req.Channel = queryParams.Get("channel")
	req.AppName = queryParams.Get("appName")
	req.AppBundle = queryParams.Get("appBundle")
	req.Os = queryParams.Get("os")
	req.Osv = queryParams.Get("osv")
	req.DidMd5 = queryParams.Get("didMd5")
	if osVersionCode < 29 {
		req.Imei = user.Device
	} else {
		req.Oaid = user.Device
	}
	req.ImeiMd5 = queryParams.Get("imeiMd5")
	req.AndroidIdMd5 = queryParams.Get("androidIdMd5")
	req.Idfa = queryParams.Get("idfa")
	req.IdfaMd5 = queryParams.Get("idfaMd5")
	req.Ip = publicIP
	req.Ua = ua
	req.Model = queryParams.Get("model")
	req.Manufacturer = queryParams.Get("manufacturer")

	screenWidth := queryParams.Get("screenWidth")
	if screenWidth == "" {
		screenWidth = "0"
	}
	req.ScreenWidth, err = strconv.Atoi(screenWidth)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	screenHeight := queryParams.Get("screenHeight")
	if screenHeight == "" {
		screenHeight = "0"
	}
	req.ScreenHeight, err = strconv.Atoi(screenHeight)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	req.AppstoreVersion = queryParams.Get("appstoreVersion")
	req.HmsVersion = queryParams.Get("hmsVersion")
	req.DeviceType = queryParams.Get("deviceType")
	req.ConnectType = queryParams.Get("connectType")
	req.Carrier = queryParams.Get("carrier")
	req.Advertising = user.Advertising
	downReqNum := queryParams.Get("downReqNum")
	if downReqNum == "" {
		downReqNum = "0"
	}
	req.DownReqNum, err = strconv.Atoi(downReqNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	downRespNum := queryParams.Get("downRespNum")
	if downRespNum == "" {
		downRespNum = "0"
	}
	req.DownRespNum, err = strconv.Atoi(downRespNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	downCostTime := queryParams.Get("downCostTime")
	if downCostTime == "" {
		downCostTime = "0"
	}
	req.DownCostTime, err = strconv.Atoi(downCostTime)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upReqTime := queryParams.Get("upReqTime")
	if upReqTime == "" {
		upReqTime = "0"
	}
	req.UpReqTime, err = strconv.Atoi(upReqTime)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upReqNum := queryParams.Get("upReqNum")
	if upReqNum == "" {
		upReqNum = "0"
	}
	req.UpReqNum, err = strconv.Atoi(upReqNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upRespTime := queryParams.Get("upRespTime")
	if upRespTime == "" {
		upRespTime = "0"
	}
	req.UpRespTime, err = strconv.Atoi(upRespTime)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upRespNum := queryParams.Get("upRespNum")
	if upRespNum == "" {
		upRespNum = "0"
	}
	req.UpRespNum, err = strconv.Atoi(upRespNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upRespOkNum := queryParams.Get("upRespOkNum")
	if upRespOkNum == "" {
		upRespOkNum = "0"
	}
	req.UpRespOkNum, err = strconv.Atoi(upRespOkNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upCostTime := queryParams.Get("upCostTime")
	if upCostTime == "" {
		upCostTime = "0"
	}
	req.UpCostTime, err = strconv.Atoi(upCostTime)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	ecpm := queryParams.Get("ecpm")
	if ecpm == "" {
		ecpm = "0"
	}
	req.Ecpm, err = strconv.Atoi(ecpm)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	internalCode := queryParams.Get("internalCode")
	if internalCode == "" {
		internalCode = "0"
	}
	req.InternalCode, err = strconv.Atoi(internalCode)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upRespCode := queryParams.Get("upRespCode")
	if upRespCode == "" {
		upRespCode = "0"
	}
	req.UpRespCode, err = strconv.Atoi(upRespCode)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upPriceReportWinNum := queryParams.Get("upPriceReportWinNum")
	if upPriceReportWinNum == "" {
		upPriceReportWinNum = "0"
	}
	req.UpPriceReportWinNum, err = strconv.Atoi(upPriceReportWinNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upPriceReportFailedNum := queryParams.Get("upPriceReportFailedNum")
	if upPriceReportFailedNum == "" {
		upPriceReportFailedNum = "0"
	}
	req.UpPriceReportFailedNum, err = strconv.Atoi(upPriceReportFailedNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	isWin := queryParams.Get("isWin")
	if isWin == "" {
		isWin = "0"
	}
	req.IsWin, err = strconv.Atoi(isWin)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	floorPrice := queryParams.Get("floorPrice")
	if floorPrice == "" {
		floorPrice = "0"
	}
	req.FloorPrice, err = strconv.Atoi(floorPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	finalPrice := queryParams.Get("finalPrice")
	if finalPrice == "" {
		finalPrice = "0"
	}
	req.FinalPrice, err = strconv.Atoi(finalPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upPrice := queryParams.Get("upPrice")
	if upPrice == "" {
		upPrice = "0"
	}
	req.UpPrice, err = strconv.Atoi(upPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	upRespFailedNum := queryParams.Get("upRespFailedNum")
	if upRespFailedNum == "" {
		upRespFailedNum = "0"
	}
	req.UpRespFailedNum, err = strconv.Atoi(upRespFailedNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	bitcode := queryParams.Get("bitcode")
	if bitcode == "" {
		bitcode = "0"
	}
	bitcodeNum, err := strconv.Atoi(bitcode)
	req.Bitcode = int8(bitcodeNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	isReportIdfa := queryParams.Get("isReportIdfa")
	if isReportIdfa == "" {
		isReportIdfa = "0"
	}
	req.IsReportIdfa, err = strconv.Atoi(isReportIdfa)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	isReportCaid := queryParams.Get("isReportCaid")
	if isReportCaid == "" {
		isReportCaid = "0"
	}
	req.IsReportCaid, err = strconv.Atoi(isReportCaid)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	isReportIosElement := queryParams.Get("isReportIosElement")
	if isReportIosElement == "" {
		isReportIosElement = "0"
	}
	req.IsReportIosElement, err = strconv.Atoi(isReportIosElement)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	req.PlatformVersionName = queryParams.Get("platformVersionName")
	req.PlatformVersionCode = queryParams.Get("platformVersionCode")
	req.AppVersion = queryParams.Get("appVersion")
	req.IsFill = queryParams.Get("isFill")
	req.PAdId = queryParams.Get("pAdId")
	req.PAdName = queryParams.Get("PAdName")
	req.PosType = queryParams.Get("posType")

	go func() {
		err = c.service.Req(ctx, req)
	}()

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK})
	}
}

func (c *SaveDataController) Clk(ctx *gin.Context) {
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

	ua := ctx.Request.Header.Get("User-Agent")
	xForwardedFor := ctx.Request.Header.Get("X-Forwarded-For")
	var publicIP string
	if xForwardedFor != "" {
		publicIP = strings.Split(xForwardedFor, ",")[0]
	}

	clk := models.Clk{}

	queryParams := ctx.Request.URL.Query()
	osVersionCodeStr := queryParams.Get("osVersionCode")
	if osVersionCodeStr == "" {
		osVersionCodeStr = "0"
	}
	var osVersionCode int
	osVersionCode, err = strconv.Atoi(osVersionCodeStr)
	clk.Id = queryParams.Get("id")
	clk.Reqid = queryParams.Get("reqid")
	clk.AppId = queryParams.Get("appId")
	clk.PosName = queryParams.Get("posName")
	clk.EventType = queryParams.Get("eventType")

	appType := queryParams.Get("appType")
	if appType == "" {
		appType = "0"
	}
	clk.AppType, err = strconv.Atoi(appType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.PosId = queryParams.Get("posId")
	clk.PAppId = queryParams.Get("pAppId")

	pAppType := queryParams.Get("pAppType")
	if pAppType == "" {
		pAppType = "0"
	}
	clk.PAppType, err = strconv.Atoi(pAppType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.PPosId = queryParams.Get("pPosId")
	clk.Channel = queryParams.Get("channel")
	clk.AppName = queryParams.Get("appName")
	clk.AppBundle = queryParams.Get("appBundle")
	clk.Os = queryParams.Get("os")
	clk.Osv = queryParams.Get("osv")
	clk.DidMd5 = queryParams.Get("didMd5")
	if osVersionCode < 29 {
		clk.Imei = user.Device
	} else {
		clk.Oaid = user.Device
	}
	clk.ImeiMd5 = queryParams.Get("imeiMd5")
	clk.AndroidId = user.User
	clk.AndroidIdMd5 = queryParams.Get("androidIdMd5")
	clk.Idfa = queryParams.Get("idfa")
	clk.IdfaMd5 = queryParams.Get("idfaMd5")
	clk.Ip = publicIP
	clk.Ua = ua
	clk.Model = queryParams.Get("model")
	clk.Manufacturer = queryParams.Get("manufacturer")

	wrongOsvInUa := queryParams.Get("wrongOsvInUa")
	if wrongOsvInUa == "" {
		wrongOsvInUa = "0"
	}
	clk.WrongOsvInUa, err = strconv.Atoi(wrongOsvInUa)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	wrongModelInUa := queryParams.Get("wrongModelInUa")
	if wrongModelInUa == "" {
		wrongModelInUa = "0"
	}
	clk.WrongModelInUa, err = strconv.Atoi(wrongModelInUa)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.ReqWidth = queryParams.Get("reqWidth")
	clk.ReqHeight = queryParams.Get("reqHeight")
	clk.Width = queryParams.Get("width")
	clk.Height = queryParams.Get("height")
	clk.DownX = queryParams.Get("downX")
	clk.DownY = queryParams.Get("downY")
	clk.UpX = queryParams.Get("upX")
	clk.UpY = queryParams.Get("upY")

	floorPrice := queryParams.Get("floorPrice")
	if floorPrice == "" {
		floorPrice = "0"
	}
	clk.FloorPrice, err = strconv.Atoi(floorPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	finalPrice := queryParams.Get("finalPrice")
	if finalPrice == "" {
		finalPrice = "0"
	}
	clk.FinalPrice, err = strconv.Atoi(finalPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	ecpm := queryParams.Get("ecpm")
	if ecpm == "" {
		ecpm = "0"
	}
	clk.Ecpm, err = strconv.Atoi(ecpm)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clkTime := queryParams.Get("clkTime")
	if clkTime == "" {
		clkTime = "0"
	}
	clkTimeNum, err := strconv.Atoi(clkTime)
	clk.ClkTime = int8(clkTimeNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.Sld = queryParams.Get("sld")
	isServerSld := queryParams.Get("isServerSld")
	if isServerSld == "" {
		isServerSld = "0"
	}
	clk.IsServerSld, err = strconv.Atoi(isServerSld)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	isServerReplaceXy := queryParams.Get("isServerReplaceXy")
	if isServerReplaceXy == "" {
		isServerReplaceXy = "0"
	}
	clk.IsServerReplaceXy, err = strconv.Atoi(isServerReplaceXy)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	isLogicPixel := queryParams.Get("isLogicPixel")
	if isLogicPixel == "" {
		isLogicPixel = "0"
	}
	clk.IsLogicPixel, err = strconv.Atoi(isLogicPixel)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.MgDealId = queryParams.Get("mgDealId")
	clk.Adid = queryParams.Get("adid")
	clk.OaidMd5 = queryParams.Get("oaidMd5")
	clk.CaidMulti = queryParams.Get("caidMulti")
	clk.SdkVersion = queryParams.Get("sdkVersion")
	isSkipReport := queryParams.Get("isSkipReport")
	if isSkipReport == "" {
		isSkipReport = "0"
	}
	clk.IsSkipReport, err = strconv.Atoi(isSkipReport)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	connectType := queryParams.Get("connectType")
	if connectType == "" {
		connectType = "0"
	}
	clk.ConnectType, err = strconv.Atoi(connectType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	carrier := queryParams.Get("carrier")
	if carrier == "" {
		carrier = "0"
	}
	clk.Carrier, err = strconv.Atoi(carrier)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.Dpi = queryParams.Get("dpi")
	clickpointType := queryParams.Get("clickpointType")
	if clickpointType == "" {
		clickpointType = "0"
	}
	clk.ClickpointType, err = strconv.Atoi(clickpointType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clickpointReplaceType := queryParams.Get("clickpointReplaceType")
	if clickpointReplaceType == "" {
		clickpointReplaceType = "0"
	}
	clk.ClickpointReplaceType, err = strconv.Atoi(clickpointReplaceType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	clk.Xdpi = queryParams.Get("xdpi")
	clk.Advertising = user.Advertising
	clk.PlatformVersionName = queryParams.Get("platformVersionName")
	clk.PlatformVersionCode = queryParams.Get("platformVersionCode")
	clk.AppVersion = queryParams.Get("appVersion")

	go func() {
		err = c.service.Clk(ctx, clk)
	}()

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK})
	}
}

func (c *SaveDataController) Win(ctx *gin.Context) {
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

	win := models.Win{}
	queryParams := ctx.Request.URL.Query()
	win.Id = queryParams.Get("id")
	win.AndroidId = user.User
	win.Reqid = queryParams.Get("reqid")
	win.Tagid = queryParams.Get("tagid")
	win.AppId = queryParams.Get("appId")
	win.PosId = queryParams.Get("posId")
	win.PosName = queryParams.Get("posName")
	win.EventType = queryParams.Get("eventType")
	win.PAppId = queryParams.Get("pAppId")
	win.PPosId = queryParams.Get("pPosId")
	ecpm := queryParams.Get("ecpm")
	if ecpm == "" {
		ecpm = "0"
	}
	win.Ecpm, err = strconv.Atoi(ecpm)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	winPrice := queryParams.Get("winPrice")
	if winPrice == "" {
		winPrice = "0"
	}
	win.WinPrice, err = strconv.Atoi(winPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	win.Adid = queryParams.Get("adid")
	win.Channel = queryParams.Get("channel")
	win.Advertising = user.Advertising
	win.PlatformVersionName = queryParams.Get("platformVersionName")
	win.PlatformVersionCode = queryParams.Get("platformVersionCode")
	win.AppVersion = queryParams.Get("appVersion")
	win.AppName = queryParams.Get("appName")
	win.AppBundle = queryParams.Get("appBundle")

	go func() {
		err = c.service.Win(ctx, win)
	}()

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK})
	}
}

func (c *SaveDataController) Exp(ctx *gin.Context) {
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
	ua := ctx.Request.Header.Get("User-Agent")
	xForwardedFor := ctx.Request.Header.Get("X-Forwarded-For")
	var publicIP string
	if xForwardedFor != "" {
		publicIP = strings.Split(xForwardedFor, ",")[0]
	}
	exp := models.Exp{}
	queryParams := ctx.Request.URL.Query()
	osVersionCodeStr := queryParams.Get("osVersionCode")
	if osVersionCodeStr == "" {
		osVersionCodeStr = "0"
	}
	var osVersionCode int
	osVersionCode, err = strconv.Atoi(osVersionCodeStr)
	exp.Id = queryParams.Get("id")
	exp.Reqid = queryParams.Get("reqid")
	exp.AppId = queryParams.Get("appId")
	exp.PosName = queryParams.Get("posName")
	exp.EventType = queryParams.Get("eventType")

	appType := queryParams.Get("appType")
	if appType == "" {
		appType = "0"
	}
	exp.AppType, err = strconv.Atoi(appType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	exp.PosId = queryParams.Get("posId")
	exp.PAppId = queryParams.Get("pAppId")
	pAppType := queryParams.Get("pAppType")
	if pAppType == "" {
		pAppType = "0"
	}
	exp.PAppType, err = strconv.Atoi(pAppType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	exp.PPosId = queryParams.Get("pPosId")
	exp.Channel = queryParams.Get("channel")
	exp.AppName = queryParams.Get("appName")
	exp.AppBundle = queryParams.Get("appBundle")
	exp.Os = queryParams.Get("os")
	exp.Osv = queryParams.Get("osv")
	exp.DidMd5 = queryParams.Get("didMd5")
	if osVersionCode < 29 {
		exp.Imei = user.Device
	} else {
		exp.Oaid = user.Device
	}
	exp.ImeiMd5 = queryParams.Get("imeiMd5")
	exp.AndroidId = user.User
	exp.AndroidIdMd5 = queryParams.Get("androidIdMd5")
	exp.Idfa = queryParams.Get("idfa")
	exp.IdfaMd5 = queryParams.Get("idfaMd5")
	exp.Ip = publicIP
	exp.Ua = ua
	exp.Model = queryParams.Get("model")
	exp.Manufacturer = queryParams.Get("manufacturer")
	wrongOsvInUa := queryParams.Get("wrongOsvInUa")
	if wrongOsvInUa == "" {
		wrongOsvInUa = "0"
	}
	exp.WrongOsvInUa, err = strconv.Atoi(wrongOsvInUa)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	wrongModelInUa := queryParams.Get("wrongModelInUa")
	if wrongModelInUa == "" {
		wrongModelInUa = "0"
	}
	exp.WrongModelInUa, err = strconv.Atoi(wrongModelInUa)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	floorPrice := queryParams.Get("floorPrice")
	if floorPrice == "" {
		floorPrice = "0"
	}
	exp.FloorPrice, err = strconv.Atoi(floorPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	finalPrice := queryParams.Get("finalPrice")
	if finalPrice == "" {
		finalPrice = "0"
	}
	exp.FinalPrice, err = strconv.Atoi(finalPrice)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	ecpm := queryParams.Get("ecpm")
	if ecpm == "" {
		ecpm = "0"
	}
	exp.Ecpm, err = strconv.Atoi(ecpm)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	expTime := queryParams.Get("expTime")
	if expTime == "" {
		expTime = "0"
	}
	expTimeNum, err := strconv.Atoi(expTime)
	exp.ExpTime = int64(expTimeNum)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	exp.MgDealId = queryParams.Get("mgDealId")
	exp.Adid = queryParams.Get("adid")
	exp.OaidMd5 = queryParams.Get("oaidMd5")
	exp.CaidMulti = queryParams.Get("caidMulti")
	exp.SdkVersion = queryParams.Get("sdkVersion")
	supplyEcpm := queryParams.Get("supplyEcpm")
	if supplyEcpm == "" {
		supplyEcpm = "0"
	}
	exp.SupplyEcpm, err = strconv.Atoi(supplyEcpm)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	connectType := queryParams.Get("connectType")
	if connectType == "" {
		connectType = "0"
	}
	exp.ConnectType, err = strconv.Atoi(connectType)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	carrier := queryParams.Get("carrier")
	if carrier == "" {
		carrier = "0"
	}
	exp.Carrier, err = strconv.Atoi(carrier)
	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
		return
	}
	exp.Advertising = user.Advertising
	exp.PlatformVersionName = queryParams.Get("platformVersionName")
	exp.PlatformVersionCode = queryParams.Get("platformVersionCode")
	exp.AppVersion = queryParams.Get("appVersion")

	go func() {
		err = c.service.Exp(ctx, exp)
	}()

	if err != nil {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusInternalServerError, Msg: err.Error()})
	} else {
		ctx.JSON(http.StatusOK, models.Result{Code: http.StatusOK})
	}
}
