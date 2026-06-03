# mh_playlet_server

mh_playlet_server

### 模块

| 模块                      | 说明         |
| ------------------------- | ------------ |
| mh_playlet_server/core    | 核心算法模块 |
| mh_playlet_server/command | 命令行模块   |
| mh_playlet_server/cron    | 定时任务模块 |
| mh_playlet_server/api     | API 模块     |

### 初始化项目

```bash
# 初始化包名
sh ./init.sh
```

### 如何开发

```bash
# 使用air进行热更新
go install github.com/cosmtrek/air@latest

# 热更新运行cron模块
air -d -c .air/cron

# 热更新运行api模块
air -d -c .air/api

# 运行命令行
go run command/main.go client:create NAME DOMAIN

# migrate db
migrate create -ext sql -dir core/databases/migrations -seq create_users_table
migrate -database mysql://$MYSQL_DSN -path core/databases/migrations up

# godoc生成文档
go install -v golang.org/x/tools/cmd/godoc@latest
godoc

```

### 如何构建

```bash
docker build -t mh_playlet_server_api --build-arg BUILD_PATH=/api .
docker build -t mh_playlet_server_cron --build-arg BUILD_PATH=/cron .
```

### 其他

[sqlx 文档](http://jmoiron.github.io/sqlx/)
