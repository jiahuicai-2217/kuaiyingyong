package config

import (
	"strconv"

	"codeup.aliyun.com/5f197749db0493ecef90a948/Maplehaze-Base/golang_common/utilities"
)

func GetMysqlDSN() string {
	return GetConfig().Mysql.Dsn
}

func GetRedisDSN() string {
	return GetConfig().Redis.Host + ":" + GetConfig().Redis.Port
}

func GetPostgresDSN() string {
	return "host=" + GetConfig().Hologres.Connection.Host + " port=" + strconv.Itoa(GetConfig().Hologres.Connection.Port) + " dbname=" + GetConfig().Hologres.Connection.Dbname + " user=" + GetConfig().Hologres.Connection.Username + " password=" + GetConfig().Hologres.Connection.Password + " sslmode=" + GetConfig().Hologres.Connection.Sslmode
}

func GetHologresBatchSize() int {
	return GetConfig().Hologres.Write.BatchSize
}

func GetHologresWriteBatchByteSize() int64 {
	return GetConfig().Hologres.Write.BatchByteSize
}

func GetHologresWriteMaxIntervalMs() int64 {
	return GetConfig().Hologres.Write.MaxIntervalMs
}

func GetHologresThreadSize() int {
	return GetConfig().Hologres.Write.ThreadSize
}

// ClickHouse Configures
var ClickHouseDSN string = utilities.GetEnv(
	"CLICKHOUSE_DSN",
	"tcp://host:9000?username=username&password=123456&debug=false",
)

// Redis Configures //线上
var RedisDSN string = utilities.GetEnv(
	"REDIS_DSN",
	"host:6379",
)

// Mysql Configures //线上
var MysqlDSN string = utilities.GetEnv(
	"MYSQL_DSN",
	"name:123456@tcp(host:3306)/?parseTime=true",
)

var PostgresDSN string = utilities.GetEnv( //线上
	"POSTGRES_DSN",
	"host=host port=80 dbname=app_chigua_playlet user=BASIC$user password=123456 sslmode=disable",
)

var PostgresPlatformDSN string = utilities.GetEnv(
	"POSTGRES_PLATFORM_DSN",
	"host=host port=80 dbname=mh_platform user=BASIC$maplehaze password=123456 sslmode=disable",
)

var HologresWriteMode int = utilities.GetEnvInt(
	"HOLOGRES_WRITEMODE",
	0,
)

var HologresBatchSize int = utilities.GetEnvInt(
	"HOLOGRES_BATCHSIZE",
	8192,
)

var HologresWriteBatchByteSize int64 = utilities.GetEnvInt64(
	"HOLOGRES_WRITE_BATCH_BYTE_SIZE",
	33554432,
)

var HologresWriteMaxIntervalMs int64 = utilities.GetEnvInt64(
	"HOLOGRES_WRITE_MAX_INTERVAL_MS",
	60000,
)

var HologresThreadSize int = utilities.GetEnvInt(
	"HOLOGRES_THREADSIZE",
	1,
)
