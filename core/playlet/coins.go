package playlet

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/playlet/repositories"
	"mh_playlet_server/core/utils/constant"
	"time"

	"github.com/redis/go-redis/v9"
)

type CoinsService struct {
	repository        *repositories.CoinsRepository
	userRepository    *repositories.UserRepository
	playletRepository *repositories.PlayletRepository
}

func NewCoinsService(db *sql.DB, redis *redis.Client) *CoinsService {
	repository := repositories.NewCoinsRepository(db, redis)
	userRepository := repositories.NewUserRepository(db, redis)
	playletRepository := repositories.NewPlayletRepository(db, redis)
	return &CoinsService{repository, userRepository, playletRepository}
}

func (s *CoinsService) GetOwnCoinsList(ctx context.Context, m *map[string]interface{}) (coins []models.GoldCoinsDetail, err error) {
	coins, err = s.repository.GetOwnCoinsList(ctx, m, false)
	return
}

func (s *CoinsService) ExchangeMoneyDetail(ctx context.Context) (coinsMondy []models.GoldCoinsMoney, err error) {
	coinsMondy, err = s.repository.ExchangeMoneyDetail(ctx, false)
	return
}
func (s *CoinsService) Withdrawal(ctx context.Context, m *map[string]interface{}) (err error) {

	var user models.User
	user, err = s.userRepository.UserDetail(ctx, (*m)["userId"].(int64), false)

	if int64((*m)["withdrawalCoin"].(float64)) != int64((*m)["withdrawalMoney"].(float64))*10000 {
		err = fmt.Errorf("an error occurred: %s", "金额和金币兑换问题")
		return
	}
	if user.GoldCoins < int64((*m)["withdrawalCoin"].(float64)) {
		err = fmt.Errorf("an error occurred: %s", "当前账户金额不足")
		return
	}
	(*m)["withdrawalTime"] = time.Now().Format("2006-01-02 15:04:05")
	(*m)["withdrawalCompanyTime"] = "2020.01.20"
	(*m)["lastCoin"] = user.GoldCoins - int64((*m)["withdrawalCoin"].(float64))
	(*m)["user"] = user.User
	(*m)["withdrawalFrequency"] = user.WithdrawalFrequency
	if user.WithdrawalFrequency > 0 {
		// err = fmt.Errorf("an er ror occurred:%s", "您不是新用户")
		err = errors.New("您已不是新用户!")
		return
	}
	err = s.repository.Withdrawal(ctx, m, false)
	s.userRepository.UserDetail(ctx, (*m)["userId"].(int64), true)
	return
}
func (s *CoinsService) AddCoins(ctx context.Context, m *map[string]interface{}) (err error, money int64) {
	if (*m)["goldCoinsOperation"] == 0 {
		return
	}
	nowTime := time.Now().Format("2006-01-02")
	todayRecord := (*m)["todayRecord"].(models.TodayRecord)
	useType := int64((*m)["useType"].(float64))
	adsType := int64((*m)["adsType"].(float64))
	getTwoPrize := (*m)["getTwoPrize"].(models.GetTwoPrize)
	nowMoeny := int(constant.CoinType[adsType][useType])
	if (*m)["allCoins"].(int64) > 150000 || nowMoeny > 10000 {
		return
	}

	if nowTime == todayRecord.Time {
		if todayRecord.Coins >= 10000 {
			return
		}
		todayRecord.Coins = todayRecord.Coins + nowMoeny
	} else {
		todayRecord.Time = nowTime
		todayRecord.Coins = nowMoeny
		// getTwoPrize.Ads = 0
		// getTwoPrize.Once = 0
	}

	// if useType == 1 && getTwoPrize.Once != 2 || useType == 1 && getTwoPrize.Ads != adsType || useType == 0 && getTwoPrize.Once == 1 || useType == 0 && getTwoPrize.Once == 2 {
	// 	return
	// }

	if useType == 0 && getTwoPrize.Ads == 1 && adsType == 1 || useType == 1 && getTwoPrize.Ads == 1 && adsType == 1 {
		return
	}

	if useType == 0 && adsType != 1 {
		getTwoPrize.Once = 1
	}
	if useType == 0 && adsType == 1 {
		// getTwoPrize.Once = 0
		getTwoPrize.Ads = 1
	}

	// if useType == 1 && adsType == 1 {
	// 	getTwoPrize.Ads = adsType
	// 	getTwoPrize.Once = 1
	// }

	if useType == 1 && getTwoPrize.Once == 2 {
		getTwoPrize.Once = 0
		// getTwoPrize.Ads = 0
	}
	if useType == 1 && getTwoPrize.Ads == 2 {
		// getTwoPrize.Once = 0
		getTwoPrize.Ads = 0
	}

	(*m)["goldCoinsOperation"] = constant.CoinType[adsType][useType]
	if (*m)["goldCoinsOperation"] == 0 {
		return
	}

	(*m)["goldCoins"] = (*m)["goldCoins"].(int64) + (*m)["goldCoinsOperation"].(int64)
	(*m)["allCoins"] = (*m)["allCoins"].(int64) + (*m)["goldCoinsOperation"].(int64)

	if (*m)["getTwoPrize"], err = json.Marshal(getTwoPrize); err != nil {
		log.Println("Error converting map to JSON:", err)
		return
	}
	if (*m)["todayRecord"], err = json.Marshal(todayRecord); err != nil {
		log.Println("Error converting map to JSON:", err)
		return
	}

	money = constant.CoinType[adsType][useType]
	err = s.repository.AddCoins(ctx, m, false)
	s.userRepository.UserDetail(ctx, (*m)["userId"].(int64), true)
	return
}

func (s *CoinsService) SetPrize(ctx context.Context, getTwoPrize string, userId int64) (err error) {
	err = s.repository.SetPrize(ctx, getTwoPrize, userId, false)
	s.userRepository.UserDetail(ctx, userId, true)
	return
}
func (s *CoinsService) GetCoins(ctx context.Context) (err error, coinType map[int64][]int64) {
	err, coinType = s.repository.GetCoins(ctx, false)
	return
}
