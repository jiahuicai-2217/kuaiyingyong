package config

import "codeup.aliyun.com/5f197749db0493ecef90a948/Maplehaze-Base/golang_common/utilities"

// Base Configures

var SSHTunnelHost string = utilities.GetEnv(
	"SSH_TUNNEL_HOST",
	"ecs.maplehaze.cn",
)

var SSHTunnelPort string = utilities.GetEnv(
	"SSH_TUNNEL_PORT",
	"22",
)

var SSHTunnelUser string = utilities.GetEnv(
	"SSH_TUNNEL_USER",
	"root",
)

var SSHTunnelPassword string = utilities.GetEnv(
	"SSH_TUNNEL_PASSWORD",
	"",
)

var SSHTunnelPrivateKey string = utilities.GetEnv(
	"SSH_TUNNEL_PRIVATE_KEY", ///Users/hansong/hansongsong/fenglan/pem  /Users/abenx/Works/Maplehaze
	"/Users/abenx/Works/Maplehaze/maplehaze-ecs.pem",
)
