package config

var (
	config *Config
)

func GetConfig() *Config {
	if config == nil {
		panic("config is nil, please call config.Init() first")
	}
	return config
}

func SetConfig(conf *Config) {
	config = conf
}

// todo  按需进行初始化和加载
type Config struct {
	Hologres HologresConfig `yaml:"hologres"`
	Redis    RedisConfig    `yaml:"redis"`
	Mysql    MysqlConfig    `yaml:"mysql"`
}

type MysqlConfig struct {
	Dsn string `yaml:"dsn"`
}
type RedisConfig struct {
	Host         string `yaml:"host"`
	Port         string `yaml:"port"`
	Password     string `yaml:"password"`
	DB           int    `yaml:"db"`
	PoolSize     int    `yaml:"pool_size"`
	MinIdleConns int    `yaml:"min_idle_conns"`
}

type HologresConfig struct {
	Connection HologresConnectionConfig `yaml:"connection"`
	Write      HologresWriteConfig      `yaml:"write"`
}

type HologresConnectionConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Dbname   string `yaml:"dbname"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Sslmode  string `yaml:"sslmode"`
}

type HologresWriteConfig struct {
	BatchSize     int   `yaml:"batch_size"`
	BatchByteSize int64 `yaml:"batch_byte_size"`
	MaxIntervalMs int64 `yaml:"max_interval_ms"`
	ThreadSize    int   `yaml:"thread_size"`
}
