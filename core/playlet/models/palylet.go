package models

import "time"

type Result struct {
	Code int64       `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

type PageResult struct {
	Result  interface{} `json:"result"`
	PageNum int64       `json:"pageNum"`
	PageId  int64       `json:"pageId"`
}

type Playlet struct {
	PlayletId     int64  `json:"playletId"`
	Title         string `json:"title"`
	FirstLink     string `json:"firstLink"`
	Description   string `json:"description"`
	PlayletBg     string `json:"playletBg"`
	PlayletTotal  string `json:"playletTotal"`
	IsNewPlaylet  string `json:"isNewPlaylet"`
	IsOverPlaylet string `json:"isOverPlaylet"`
	CreatedTime   string `json:"createdTime"`
	UpdatedTime   string `json:"updatedTime"`
}

type PlayletChapter struct {
	PlayletChapterId     int64  `json:"playletChapterId"`
	PlayletId            string `json:"playletId"`
	PlayletChapterNumber string `json:"playletChapterNumber"`
	Title                string `json:"title"`
	Description          string `json:"description"`
	PlayletBg            string `json:"playletBg"`
	Series               string `json:"series"`
	PlayletLink          string `json:"playletLink"`
	PlayletLock          string `json:"playletLock"`
	CreatedTime          string `json:"createdTime"`
	UpdatedTime          string `json:"updatedTime"`
}

type PlayletUser struct {
	Id     int64 `json:"id"`
	UserId int64 `json:"userId"`
	// PlayletId int64 `json:"playletId"`
	// PlayletChapterNumber string `json:"playletChapterNumber"`
	PlayletUnlock string `json:"playletUnlock"`
}

type User struct {
	UserId              int64       `json:"userId"`
	UserNameId          int64       `json:"userNameId"`
	UserName            string      `json:"userName"`
	Device              string      `json:"device"`
	Mac                 string      `json:"mac"`
	User                string      `json:"user"`
	Advertising         string      `json:"advertising"`
	GoldCoins           int64       `json:"goldCoins"`
	Alipay              string      `json:"alipay"`
	AdsCoins            string      `json:"adsCoins"`
	WithdrawalFrequency int64       `json:"withdrawalFrequency"`
	TodayRecord         TodayRecord `json:"todayRecord"`
	AllCoins            int64       `json:"allCoins"`
	GetTwoPrize         GetTwoPrize `json:"getTwoPrize"`
}
type TodayRecord struct {
	Time  string `json:"time"`
	Coins int    `json:"coins"`
}
type GetTwoPrize struct {
	Ads  int64 `json:"ads"`
	Once int64 `json:"once"`
}
type AdsCoins struct {
	Time string `json:"time"`
	Once int    `json:"once"`
}
type GoldCoinsMoney struct {
	Id          int64  `json:"id"`
	Money       int8   `json:"money"`
	Description string `json:"description"`
}
type GoldCoinsDetail struct {
	Id                 int64     `json:"id"`
	UserId             int64     `json:"userId"`
	GoldCoins          int64     `json:"goldCoins"`
	GoldCoinsOperation int64     `json:"goldCoinsOperation"`
	GoldCoinsType      int8      `json:"goldCoinsType"`
	Description        string    `json:"description"`
	UpdatedTimeType    time.Time `json:"updatedTimeType"`
	UpdatedTime        string    `json:"updatedTime"`
}

type Withdrawal struct {
	Id                    int64  `json:"id"`
	UserId                int64  `json:"userId"`
	UserIphone            string `json:"userIphone"`
	UserRealName          string `json:"userRealName"`
	WithdrawalMoney       int64  `json:"withdrawalMoney"`
	WithdrawalCoin        int64  `json:"withdrawalCoin"`
	User                  string `json:"user"`
	LastCoin              int64  `json:"lastCoin"`
	IsWithdrawal          int8   `json:"isWithdrawal"`
	WithdrawalTime        string `json:"withdrawalTime"`
	WithdrawalCompanyTime string `json:"withdrawalCompanyTime"`
}

type AdsPlatform struct {
	Platform string                       `json:"platform"`
	AdsAll   map[string]map[string]string `json:"adsAll"`
}
