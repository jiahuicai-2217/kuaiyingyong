package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/utils/constant"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type UserRepository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewUserRepository(db *sql.DB, redis *redis.Client) *UserRepository {
	return &UserRepository{db, redis}
}

func (r *UserRepository) UserDetail(ctx context.Context, user int64, refreshCache bool) (users models.User, err error) {
	// cacheKey := constant.MH_PLAYLET_USERS

	cacheKey := fmt.Sprintf(constant.MH_PLAYLET_USERS, user)
	// //线上 上线记得把缓存打开 begin
	if !refreshCache {
		var cacheMap map[string]string
		if cacheMap, err = r.redis.HGetAll(ctx, cacheKey).Result(); err == nil && len(cacheMap) != 0 {

			if users.UserId, err = strconv.ParseInt(cacheMap["userId"], 10, 64); err != nil {
				return
			}
			if users.UserNameId, err = strconv.ParseInt(cacheMap["userNameId"], 10, 64); err != nil {
				return
			}
			if users.GoldCoins, err = strconv.ParseInt(cacheMap["goldCoins"], 10, 64); err != nil {
				return
			}
			if users.WithdrawalFrequency, err = strconv.ParseInt(cacheMap["withdrawalFrequency"], 10, 64); err != nil {
				return
			}
			if users.AllCoins, err = strconv.ParseInt(cacheMap["allCoins"], 10, 64); err != nil {
				return
			}
			if err = json.Unmarshal([]byte(cacheMap["todayRecord"]), &users.TodayRecord); err != nil {
				return
			}
			if err = json.Unmarshal([]byte(cacheMap["getTwoPrize"]), &users.GetTwoPrize); err != nil {
				return
			}

			users.UserName = cacheMap["userName"]
			users.Device = cacheMap["device"]
			users.Mac = cacheMap["mac"]
			users.User = cacheMap["user"]
			users.Advertising = cacheMap["advertising"]
			users.Alipay = cacheMap["alipay"]
			users.AdsCoins = cacheMap["adsCoins"]
			return
		}
	}
	//线上  上线记得把缓存打开 end

	sqlString := `
		select
			user_id,
			user_name_id,
			user_name,
			device,
			mac,
			user,
			advertising,
			gold_coins,
			alipay,
			ads_coins,
			withdrawal_frequency,
			all_coins,
			today_record,
			get_two_prize
		from
			playlet_server.users 
		where
			user_id = ?
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	row := stmt.QueryRow(user)
	todayRecordJson := `{"time":"","coins":0}`
	getTwoPrizeJson := `{"ads":0,"once":0}`

	err = row.Scan(
		&users.UserId,
		&users.UserNameId,
		&users.UserName,
		&users.Device,
		&users.Mac,
		&users.User,
		&users.Advertising,
		&users.GoldCoins,
		&users.Alipay,
		&users.AdsCoins,
		&users.WithdrawalFrequency,
		&users.AllCoins,
		&todayRecordJson,
		&getTwoPrizeJson,
	)
	if err != nil {
		return
	}

	if err = json.Unmarshal([]byte(todayRecordJson), &users.TodayRecord); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(getTwoPrizeJson), &users.GetTwoPrize); err != nil {
		return
	}

	if err = json.Unmarshal([]byte(todayRecordJson), &users.TodayRecord); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(getTwoPrizeJson), &users.GetTwoPrize); err != nil {
		return
	}
	var todayRecordByte []byte
	if todayRecordByte, err = json.Marshal(users.TodayRecord); err != nil {
		return
	}
	var getTwoPrizeByte []byte
	if getTwoPrizeByte, err = json.Marshal(users.GetTwoPrize); err != nil {
		return
	}

	cmd := r.redis.HSet(ctx, cacheKey, map[string]interface{}{
		"userName":            users.UserName,
		"device":              users.Device,
		"mac":                 users.Mac,
		"user":                users.User,
		"advertising":         users.Advertising,
		"alipay":              users.Alipay,
		"adsCoins":            users.AdsCoins,
		"userId":              users.UserId,
		"userNameId":          users.UserNameId,
		"goldCoins":           users.GoldCoins,
		"withdrawalFrequency": users.WithdrawalFrequency,
		"allCoins":            users.AllCoins,
		"todayRecord":         string(todayRecordByte),
		"getTwoPrize":         string(getTwoPrizeByte),
	})
	if _, err = cmd.Result(); err != nil {
		return
	}
	// r.redis.Expire(ctx, cacheKey, 24*time.Hour)
	r.redis.Expire(ctx, cacheKey, 1*time.Hour)
	// if cacheBytes, err := json.Marshal(books); err == nil {
	// 	log.Println("Save Books to redis")
	// 	r.redis.Set(ctx, cacheKey, cacheBytes, 24*time.Hour).Result()
	// }

	return
}

func (r *UserRepository) EnsureByDevice(ctx context.Context, user *models.User) (users models.User, err error) {
	if user.Device == "" {
		err = fmt.Errorf("device不能为空")
		return
	}

	var userId int64
	sqlString := `
		select
			user_id
		from
			playlet_server.users
		where
			device = ?
	`
	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	err = stmt.QueryRowContext(ctx, user.Device).Scan(&userId)
	if err != nil && err != sql.ErrNoRows {
		return
	}
	if userId != 0 {
		users, err = r.UserDetail(ctx, userId, true)
		return
	}

	if user.User == "" {
		user.User = user.Device
	}

	sqlString = `
		insert into playlet_server.users
			(
				user_name_id,
				user_name,
				advertising,
				device,
				mac,
				user,
				gold_coins,
				alipay,
				ads_coins,
				withdrawal_frequency,
				today_record,
				all_coins,
				get_two_prize
			)
			values
			(
				0,
				'',
				?,
				?,
				?,
				?,
				0,
				'',
				'[{"time": "","once": 0},{"time": "","once": 0},{"time": "","once": 0},{"time": "","once": 0},{"time": "","once": 0}]',
				0,
				'{"time":"","coins":0}',
				0,
				'{"ads":0,"once":0}'
			)
	`
	stmt, err = r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	var result sql.Result
	result, err = stmt.ExecContext(
		ctx,
		user.Advertising,
		user.Device,
		user.Mac,
		user.User,
	)
	if err != nil {
		return
	}

	userId, err = result.LastInsertId()
	if err != nil {
		return
	}

	users, err = r.UserDetail(ctx, userId, true)
	return
}

func (r *UserRepository) UserAdd(ctx context.Context, user *models.User, refreshCache bool) (users models.User, err error) {

	sqlString := `
		select
			user_id,
			user_name_id,
			user_name,
			device,
			mac,
			user,
			advertising,
			gold_coins,
			alipay,
			ads_coins,
			withdrawal_frequency,
			today_record,
			all_coins,
			get_two_prize
		from
			playlet_server.users 
		where
			user = ?
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	row := stmt.QueryRow(user.User)
	todayRecordJson := `{"time":"","coins":0}`
	getTwoPrizeJson := `{"ads":0,"once":0}`

	err = row.Scan(
		&users.UserId,
		&users.UserNameId,
		&users.UserName,
		&users.Device,
		&users.Mac,
		&users.User,
		&users.Advertising,
		&users.GoldCoins,
		&users.Alipay,
		&users.AdsCoins,
		&users.WithdrawalFrequency,
		&todayRecordJson,
		&users.AllCoins,
		&getTwoPrizeJson,
	)

	if err != nil && err != sql.ErrNoRows {
		return
	}

	if err = json.Unmarshal([]byte(todayRecordJson), &users.TodayRecord); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(getTwoPrizeJson), &users.GetTwoPrize); err != nil {
		return
	}
	// withdrawal_frequency  // 提现次数
	// get_two_prize // 春哥给的记录和次数
	//all_coins 所有的金币
	if users.UserId == 0 {
		sqlString := `
		insert into playlet_server.users
			(
				user_name_id,
				user_name,
				advertising,
				device,
				mac,
				user,
				gold_coins,
				alipay,
				ads_coins,
				withdrawal_frequency,
				today_record,
				all_coins,
				get_two_prize
			)
			values
			(
				0,
				'',
				?,
				?,
				?,
				?,
				0,
				'',
				'[{"time": "","once": 0},{"time": "","once": 0},{"time": "","once": 0},{"time": "","once": 0},{"time": "","once": 0}]',
				0,
				'{"time":"","coins":0}',
				0,
				'{"ads":0,"once":0}'
			)
	`
		stmt, err = r.db.Prepare(sqlString)
		if err != nil {
			return
		}
		// defer stmt.Close()
		var result sql.Result

		if result, err = stmt.ExecContext(
			ctx,
			user.Advertising,
			user.Device,
			user.Mac,
			user.User,
		); err != nil {
			return
		}

		var insertID int64

		if insertID, err = result.LastInsertId(); err != nil {
			return
		}

		users, err = r.UserDetail(ctx, insertID, true)
		return
	}
	cacheKey := fmt.Sprintf(constant.MH_PLAYLET_USERS, &users.UserId)
	if err = json.Unmarshal([]byte(todayRecordJson), &users.TodayRecord); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(getTwoPrizeJson), &users.GetTwoPrize); err != nil {
		return
	}

	if err = json.Unmarshal([]byte(todayRecordJson), &users.TodayRecord); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(getTwoPrizeJson), &users.GetTwoPrize); err != nil {
		return
	}
	var todayRecordByte []byte
	if todayRecordByte, err = json.Marshal(users.TodayRecord); err != nil {
		return
	}
	var getTwoPrizeByte []byte
	if getTwoPrizeByte, err = json.Marshal(users.GetTwoPrize); err != nil {
		return
	}

	cmd := r.redis.HSet(ctx, cacheKey, map[string]interface{}{
		"userName":            users.UserName,
		"device":              users.Device,
		"mac":                 users.Mac,
		"user":                users.User,
		"advertising":         users.Advertising,
		"alipay":              users.Alipay,
		"adsCoins":            users.AdsCoins,
		"userId":              users.UserId,
		"userNameId":          users.UserNameId,
		"goldCoins":           users.GoldCoins,
		"withdrawalFrequency": users.WithdrawalFrequency,
		"allCoins":            users.AllCoins,
		"todayRecord":         string(todayRecordByte),
		"getTwoPrize":         string(getTwoPrizeByte),
	})
	if _, err = cmd.Result(); err != nil {
		return
	}
	r.redis.Expire(ctx, cacheKey, 24*time.Hour)

	return
}

func (r *UserRepository) UserAdsSdk(ctx context.Context, refreshCache bool) (sdkAll []models.AdsPlatform, coinType map[string]map[int64][]int64, err error) {
	// 优量汇 1
	// 小米 15
	// oppo 16
	// vivo 21
	// 华为 24
	// 视频 //插屏 //banner

	// sdkAll = []models.AdsPlatform{
	// 	{Platform: "0", AdsAll: map[string]map[string]string{
	// 		"vedio": {"appId": "10959", "posId": "61161", "victory": "4", "eventType": "1"}, //, "victory": "1", "eventType": "2"
	// 		// "banner": {"appId": "10959", "posId": "60850"},   //, "victory": "1"
	// 		"insert": {"appId": "10959", "posId": "61162", "victory": "4", "eventType": "1"}}}, //, "victory": "1", "eventType": "2"
	// 	{Platform: "0", AdsAll: map[string]map[string]string{
	// 		"vedio": {"appId": "10959", "posId": "61148", "victory": "3", "eventType": "2"},
	// 		// "banner": {"appId": "10959", "posId": "60850"},
	// 		"insert": {"appId": "10959", "posId": "61147", "victory": "3", "eventType": "2"}}},
	// 	{Platform: "0", AdsAll: map[string]map[string]string{
	// 		"vedio": {"appId": "10959", "posId": "61174", "victory": "2", "eventType": "3"},
	// 		// "banner": {"appId": "10959", "posId": "60850"},
	// 		"insert": {"appId": "10959", "posId": "61173", "victory": "2", "eventType": "3"}}},
	// 	{Platform: "0", AdsAll: map[string]map[string]string{
	// 		"vedio":  {"appId": "10959", "posId": "61158"},
	// 		"banner": {"appId": "10959", "posId": "60850"},
	// 		// "insert": {"appId": "10959", "posId": "61161", "victory": "4"},
	// 	}},
	// 	{Platform: "1", AdsAll: map[string]map[string]string{
	// 		"vedio":  {"appId": "1208226843", "posId": "6182765937775029", "ecpm": "20"},   //, "ecpm": "20"
	// 		"banner": {"appId": "1208226843", "posId": "1133232638160559", "ecpm": "20"}}}, //, "ecpm": "20" 3183923359971463
	// 	{Platform: "15", AdsAll: map[string]map[string]string{
	// 		"vedio":  {"appId": "2882303761520330793", "posId": "49aa60fab58696a91b87dff31ef090b4", "ecpm": "30"},                                                   //, "ecpm": "30"
	// 		"banner": {"appId": "2882303761520330793", "posId": "de49e8af52aaabaaa45d5cf122f5e3d7", "posIdTwo": "c491c008097638db9402abe2fd9cb82e", "ecpm": "30"}}}, //, "ecpm": "30"
	// 	{Platform: "16", AdsAll: map[string]map[string]string{
	// 		"vedio":  {"appId": "31965111", "posId": "1897229", "ecpm": "30"},                          //, "ecpm": "30"
	// 		"banner": {"appId": "31965111", "posId": "1959808", "posIdTwo": "1975270", "ecpm": "30"}}}, //, "ecpm": "30"},
	// 	{Platform: "21", AdsAll: map[string]map[string]string{
	// 		"vedio":  {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "f30766b2f9c34dc8a3564cad3adeb5fb", "ecpm": "30"},                                                   //, "ecpm": "30"
	// 		"banner": {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "62c9829a07eb4731b7814549d299dd7f", "posIdTwo": "e5400ade28164158ab2d37b92c5f8ba7", "ecpm": "30"}}}, //, "ecpm": "30"
	// 	{Platform: "22", AdsAll: map[string]map[string]string{
	// 		"vedio":  {"appId": "10959", "posId": "60670", "ecpm": "30"},                      //, "ecpm": "30"it
	// 		"banner": {"appId": "10959", "posId": "60850", "posIdTwo": "60850", "ecpm": "30"}, //, "ecpm": "30"
	// 	}},
	// }
	// // coinType = constant.CoinType
	// for key, value := range constant.CoinType {
	// 	coinType[key] = append([]int64(nil), value...)
	// }

	// coinType = map[int64][]int64{
	// 	0: {0, 0},
	// 	1: {2000, 6000},
	// 	2: {200, 200},
	// 	3: {200, 200},
	// }

	sdkAll = constant.GetSdkAll()
	return
}
