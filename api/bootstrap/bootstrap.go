package bootstrap

import (
	"database/sql"
	"log"
	"mh_playlet_server/api/controllers"
	"mh_playlet_server/core/config"
	"mh_playlet_server/core/playlet"

	"codeup.aliyun.com/5f197749db0493ecef90a948/Maplehaze-Base/golang_common/databases"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// 在这里初始化各种服务对象
func SetupServer(server *gin.Engine) {

	log.Println("connecting databases...")
	var mysql *sql.DB
	// var postgres *sql.DB
	var redis *redis.Client
	var err error

	if config.IsDebug == "true" {

		_, mysql, err = databases.NewMysqlSQLSSHTunnel(
			config.SSHTunnelHost,
			config.SSHTunnelPort,
			config.SSHTunnelUser,
			config.SSHTunnelPassword,
			config.SSHTunnelPrivateKey,
			config.GetMysqlDSN(),
		)
		if err != nil {
			log.Panicln(err)
		}

		// _, postgres, err = databases.NewPostgresSSHTunnel(
		// 	config.SSHTunnelHost,
		// 	config.SSHTunnelPort,
		// 	config.SSHTunnelUser,
		// 	config.SSHTunnelPassword,
		// 	config.SSHTunnelPrivateKey,
		// 	config.GetPostgresDSN(),
		// )
		// if err != nil {
		// 	log.Panicln(err)
		// }
		// 初始化Redis SSH隧道连接
		_, redis, err = databases.NewRedisSSHTunnel(
			config.SSHTunnelHost,
			config.SSHTunnelPort,
			config.SSHTunnelUser,
			config.SSHTunnelPassword,
			config.SSHTunnelPrivateKey,
			config.GetRedisDSN(),
		)
		if err != nil {
			log.Panicln(err)
		}

	} else {
		// postgres, err = databases.NewPostgres(config.PostgresDSN)
		// if err != nil {
		// 	log.Panicln(err)
		// }

		mysql, err = databases.NewMysqlSQL(config.GetMysqlDSN())

		if err != nil {
			log.Panicln(err)
		}
		redis = databases.NewRedisV9(config.GetRedisDSN())
	}

	holoClientInit := databases.NewHologres(
		config.GetPostgresDSN(),
		0,
		config.HologresBatchSize,
		config.HologresThreadSize,
		config.HologresWriteBatchByteSize,
		config.HologresWriteMaxIntervalMs,
	)

	testGroup := server.Group("/test")
	{
		testGroup.GET(
			"/alive",
			func(ctx *gin.Context) {

			},
		)
	}

	userService := playlet.NewUserService(mysql, redis)
	userController := controllers.NewUserController(userService)
	userGroup := server.Group("/api/v1/user")
	{
		userGroup.POST("/detail", userController.UserDetail)

		userGroup.POST("/add", userController.UserAdd)

		userGroup.POST("/ads/sdk", userController.UserAdsSdk)
	}

	playletService := playlet.NewPlayletService(mysql, redis)
	playletController := controllers.NewPlayletController(playletService, userService)
	playletGroup := server.Group("/api/v1/playlet")
	{

		playletGroup.POST("/detail", playletController.PlayletDetail)

		playletGroup.POST("/chapter/detail", playletController.PlayletChapterDetail)

		playletGroup.POST("/get/user/chapter", playletController.GetUserPlayletChapter)

		playletGroup.POST("/set/user/chapter", playletController.SetUserPlayletChapter)
	}

	coinsService := playlet.NewCoinsService(mysql, redis)
	coinsController := controllers.NewCoinsController(coinsService, userService, playletService)
	coinsGroup := server.Group("/api/v1/coins")
	{

		coinsGroup.POST("/exchange/money/detail", coinsController.ExchangeMoneyDetail)

		coinsGroup.POST("/get/own/coins/list", coinsController.GetOwnCoinsList)

		coinsGroup.POST("/withdrawal", coinsController.Withdrawal)

		coinsGroup.POST("/add/coins", coinsController.AddCoins)

		coinsGroup.GET("/set/prize", coinsController.SetPrize)

		coinsGroup.POST("/get/coins", coinsController.GetCoins)
	}

	complianceService := playlet.NewComplianceService(mysql, redis)
	complianceController := controllers.NewComplianceController(complianceService)
	complianceGroup := server.Group("/api/v1/compliance")
	{
		complianceGroup.GET("/status", complianceController.Status)

		complianceGroup.POST("/agree", complianceController.Agree)
	}

	teenService := playlet.NewTeenService(mysql)
	teenController := controllers.NewTeenController(teenService)
	teenGroup := server.Group("/api/v1/teen")
	{
		teenGroup.POST("/popup/confirm", teenController.PopupConfirm)

		teenGroup.POST("/enable", teenController.Enable)

		teenGroup.POST("/disable", teenController.Disable)
	}

	saveDataService := playlet.NewSaveDataService(holoClientInit)
	saveDataController := controllers.NewSaveDataController(saveDataService)
	saveDataGroup := server.Group("/api/v1/save/data")
	{
		saveDataGroup.GET("/req", saveDataController.Req)

		saveDataGroup.GET("/clk", saveDataController.Clk)

		saveDataGroup.GET("/win", saveDataController.Win)

		saveDataGroup.GET("/exp", saveDataController.Exp)
	}

}
