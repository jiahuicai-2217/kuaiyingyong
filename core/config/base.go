package config

import "codeup.aliyun.com/5f197749db0493ecef90a948/Maplehaze-Base/golang_common/utilities"

// Base Configures

var ServerPort string = utilities.GetEnv(
	"SERVER_PORT",
	"8080",
)

var FrontendServerPort string = utilities.GetEnv(
	"FRONTEND_SERVER_PORT",
	"8081",
)

var IsDebug string = utilities.GetEnv(
	"IS_DEBUG",
	"true", // 跳板机 true  不使用跳板机 false
)

var AutoUpdate bool = utilities.GetEnvBool(
	"AUTO_UPDATE",
	false,
)

var UpdateHour string = utilities.GetEnv(
	"UPDATE_HOUR",
	"02",
)

var UpdateMinute string = utilities.GetEnv(
	"UPDATE_MINUTE",
	"00",
)
