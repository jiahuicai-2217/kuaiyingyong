package repositories

import (
	"context"
	"database/sql"
	"log"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/utils/constant"

	"github.com/redis/go-redis/v9"
)

type CoinsRepository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewCoinsRepository(db *sql.DB, redis *redis.Client) *CoinsRepository {
	return &CoinsRepository{db, redis}
}

func (r *CoinsRepository) GetOwnCoinsList(ctx context.Context, m *map[string]interface{}, refreshCache bool) (coins []models.GoldCoinsDetail, err error) {

	// cacheKey := rediskeys.MH_READER_BOOKS_LIST_ALL

	// if !refreshCache {
	// 	if cacheString, err := r.redis.Get(ctx, cacheKey).Result(); err == nil {
	// 		err = json.Unmarshal([]byte(cacheString), &books)
	// 		if err == nil && len(books) > 0 {
	// 			log.Println("Get Books all list from redis")
	// 			return books, nil
	// 		}
	// 	}
	// }
	//SELECT * FROM `gold_coins_detail` WHERE user_id = 67 LIMIT 2
	//WHERE user_id = 67 LIMIT 10 OFFSET 40
	sqlString := `  
		select
			id,
			user_id,
			gold_coins,
			gold_coins_operation,
			gold_coins_type,
			description,
			updated_time
		from
		    playlet_server.gold_coins_detail 
		where 
			user_id = ?
		limit ? offset ?
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	rows, err := stmt.Query((*m)["userId"], int64((*m)["pageNum"].(float64)), int64((*m)["pageId"].(float64)-1)*int64((*m)["pageNum"].(float64)))
	if err != nil {
		return
	}

	defer rows.Close()

	for rows.Next() {
		var coin models.GoldCoinsDetail
		if err = rows.Scan(
			&coin.Id,
			&coin.UserId,
			&coin.GoldCoins,
			&coin.GoldCoinsOperation,
			&coin.GoldCoinsType,
			&coin.Description,
			&coin.UpdatedTimeType,
		); err != nil {
			return
		}
		coin.UpdatedTime = coin.UpdatedTimeType.Format("2006-01-02 15:04:05")
		coins = append(coins, coin)
	}
	if len(coins) < 1 {
		coins = []models.GoldCoinsDetail{}
	}

	if err = rows.Close(); err != nil {
		return
	}
	if err = rows.Err(); err != nil {
		return
	}

	// if cacheBytes, err := json.Marshal(books); err == nil {
	// 	log.Println("Save Books all list to redis")
	// 	r.redis.Set(ctx, cacheKey, cacheBytes, 24*time.Hour*36500).Result()
	// }

	return
}

func (r *CoinsRepository) ExchangeMoneyDetail(ctx context.Context, refreshCache bool) (coins []models.GoldCoinsMoney, err error) {

	// cacheKey := rediskeys.MH_READER_BOOKS_LIST_ALL

	// if !refreshCache {
	// 	if cacheString, err := r.redis.Get(ctx, cacheKey).Result(); err == nil {
	// 		err = json.Unmarshal([]byte(cacheString), &books)
	// 		if err == nil && len(books) > 0 {
	// 			log.Println("Get Books all list from redis")
	// 			return books, nil
	// 		}
	// 	}
	// }
	//SELECT * FROM `gold_coins_detail` WHERE user_id = 67 LIMIT 2
	//WHERE user_id = 67 LIMIT 10 OFFSET 40
	sqlString := `  
		select
			id,
			money,
			description
		from
		    playlet_server.gold_coins_money 
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return
	}

	defer rows.Close()

	for rows.Next() {
		var coin models.GoldCoinsMoney
		if err = rows.Scan(
			&coin.Id,
			&coin.Money,
			&coin.Description,
		); err != nil {
			return
		}
		coins = append(coins, coin)
	}
	if len(coins) < 1 {
		coins = []models.GoldCoinsMoney{}
	}
	if err = rows.Close(); err != nil {
		return
	}
	if err = rows.Err(); err != nil {
		return
	}

	// if cacheBytes, err := json.Marshal(books); err == nil {
	// 	log.Println("Save Books all list to redis")
	// 	r.redis.Set(ctx, cacheKey, cacheBytes, 24*time.Hour*36500).Result()
	// }

	return
}

func (r *CoinsRepository) Withdrawal(ctx context.Context, m *map[string]interface{}, refreshCache bool) (err error) {

	tx, err := r.db.Begin()

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	sqlString := `
		update playlet_server.users
		set
			gold_coins = ?,
			withdrawal_frequency = ?
		where
			user_id = ?
		`
	stmt, err := tx.Prepare(sqlString)
	if err != nil {
		log.Println("(*m)[].(models.User).WithdrawalFrequency-22-3-", err)
		return
	}
	defer stmt.Close()
	_, err = stmt.ExecContext(
		ctx,
		(*m)["lastCoin"],
		(*m)["withdrawalFrequency"].(int64)+1,
		(*m)["userId"],
	)
	if err != nil {
		return
	}

	sqlString = `
		insert into playlet_server.withdrawal
			(
				user_id,
				user_iphone,
				user_real_name,
				withdrawal_money,
				withdrawal_coin,
				user,
				last_coin,
				is_withdrawal,
				withdrawal_time,
				withdrawal_company_time
			)
			values
			(
				?,
				?,
				?,
				?,
				?,
				?,
				?,
				?,
				?,
				?
			)
		`

	stmt, err = tx.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(
		ctx,
		(*m)["userId"],
		(*m)["userIphone"],
		(*m)["userRealName"],
		(*m)["withdrawalMoney"],
		(*m)["withdrawalCoin"],
		(*m)["user"],
		(*m)["lastCoin"],
		0,
		(*m)["withdrawalTime"],
		(*m)["withdrawalCompanyTime"],
	)
	if err != nil {
		return
	}

	sqlString = `
		insert into playlet_server.gold_coins_detail
			(
				user_id,
				gold_coins,
				gold_coins_operation,
				gold_coins_type,
				description,
				updated_time
			)
			values
			(
				?,
				?,
				?,
				?,
				?,
				?
			)
		`

	stmt, err = tx.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(
		ctx,
		(*m)["userId"],
		(*m)["lastCoin"],
		(*m)["withdrawalCoin"],
		0,
		"金币提现",
		(*m)["withdrawalTime"],
	)
	if err != nil {
		return
	}

	err = tx.Commit()
	if err != nil {
		return
	}

	return
}

func (r *CoinsRepository) AddCoins(ctx context.Context, m *map[string]interface{}, refreshCache bool) (err error) {

	tx, err := r.db.Begin()
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	sqlString := `
		insert into playlet_server.gold_coins_detail
			(
				user_id,
				gold_coins,
				gold_coins_operation,
				gold_coins_type,
				description,
				updated_time
			)
			values
			(
				?,
				?,
				?,
				?,
				?,
				?
			)
		`

	var stmt *sql.Stmt
	stmt, err = tx.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(
		ctx,
		(*m)["userId"],
		(*m)["goldCoins"],
		(*m)["goldCoinsOperation"],
		(*m)["goldCoinsType"],
		(*m)["description"],
		(*m)["updatedTime"],
	)
	if err != nil {
		return
	}

	sqlString = `
		update playlet_server.users
		set
			gold_coins = ?,
			today_record = ?,
			all_coins = ?,
			get_two_prize = ?
		where
			user_id = ?
		`
	stmt, err = tx.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(
		ctx,
		(*m)["goldCoins"],
		(*m)["todayRecord"],
		(*m)["allCoins"],
		(*m)["getTwoPrize"],
		(*m)["userId"],
	)
	if err != nil {
		return
	}

	err = tx.Commit()
	if err != nil {
		return
	}

	return
}

func (r *CoinsRepository) SetPrize(ctx context.Context, getTwoPrize string, userId int64, refreshCache bool) (err error) {
	sqlString := `
	update playlet_server.users
	set
		get_two_prize = ?
	where
		user_id = ? 
	`
	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()
	_, err = stmt.ExecContext(
		ctx,
		getTwoPrize,
		userId,
	)
	return
}

func (r *CoinsRepository) GetCoins(ctx context.Context, refreshCache bool) (err error, coinType map[int64][]int64) {
	coinType = constant.CoinType
	return
}
