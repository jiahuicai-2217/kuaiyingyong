package constant

import (
	"mh_playlet_server/core/playlet/models"
)

var CoinType map[int64][]int64 = map[int64][]int64{
	0: {0, 0},
	1: {2000, 6000},
	2: {200, 200},
	3: {200, 200},
}
var CoinTypeNo map[string]map[int64][]int64 = map[string]map[int64][]int64{
	"vedio": {0: {0, 0},
		1: {0, 0},
		2: {0, 0},
		3: {0, 0}},
	"banner": {0: {0, 0},
		1: {0, 0},
		2: {0, 0},
		3: {0, 0}},
	"insert": {0: {0, 0},
		1: {0, 0},
		2: {0, 0},
		3: {0, 0}},
}

const (
	MH_PLAYLET_USERS       = "mh_playlet_users:%d"
	MH_PLAYLET_PLAYLET_ALL = "mh_playlet_playlet_all" // status
	// MH_READER_BOOKS_WITH_DETAIL           = "MH_READER_BOOKS_WITH_DETAIL"
	// MH_READER_BOOKS_WITH_DETAIL_BY_STATUS = "mh_reader_books_with_detail_by_status_%d" // status
	// MH_READER_BOOK                        = "mh_reader_book_%s"                        // book_id
	// MH_READER_BOOKS_LIST                  = "mh_reader_books_list_%s"                  // list_id
	// MH_READER_BOOKS_LIST_ALL              = "mh_reader_books_list_all"
	// MH_READER_CHAPTERS                    = "mh_reader_chapters_%s" // book_id
	// MH_READER_CHAPTER                     = "mh_chapter_%s"         // chapter_id
)

// fmt.Println("os.Getenv(MY_ENV):----------", os.Getenv("MY_ENV"))

var MY_ENV = ""

// 优量汇 1
// 小米 15
// oppo 16
// vivo 21
// 华为 24
// 视频 //插屏 //banner
// victory代表广告的权重
func GetSdkAll() []models.AdsPlatform {
	var SdkAll = []models.AdsPlatform{
		{Platform: "0", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "10959", "posId": "61161", "victory": "4", "eventType": "1"},   //, "victory": "1", "eventType": "2"
			"insert": {"appId": "10959", "posId": "61162", "victory": "4", "eventType": "1"}}}, //, "victory": "1", "eventType": "2"
		{Platform: "0", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "10959", "posId": "61148", "victory": "3", "eventType": "2"},
			"insert": {"appId": "10959", "posId": "61147", "victory": "3", "eventType": "2"}}},
		{Platform: "0", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "10959", "posId": "61174", "victory": "2", "eventType": "3"},
			"insert": {"appId": "10959", "posId": "61173", "victory": "2", "eventType": "3"}}},
		{Platform: "0", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "10959", "posId": "61158"},
			"banner": {"appId": "10959", "posId": "60850"},
		}},
		{Platform: "1", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "1208226843", "posId": "6182765937775029", "ecpm": "20"},   //, "ecpm": "20"
			"banner": {"appId": "1208226843", "posId": "1133232638160559", "ecpm": "20"}}}, //, "ecpm": "20" 3183923359971463
		{Platform: "15", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "2882303761520330793", "posId": "49aa60fab58696a91b87dff31ef090b4", "ecpm": "30"},                                                   //, "ecpm": "30"
			"banner": {"appId": "2882303761520330793", "posId": "de49e8af52aaabaaa45d5cf122f5e3d7", "posIdTwo": "c491c008097638db9402abe2fd9cb82e", "ecpm": "30"}}}, //, "ecpm": "30"
		{Platform: "16", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "31965111", "posId": "1897229", "ecpm": "30"},                          //, "ecpm": "30"
			"banner": {"appId": "31965111", "posId": "1959808", "posIdTwo": "1975270", "ecpm": "30"}}}, //, "ecpm": "30"},
		{Platform: "21", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "f30766b2f9c34dc8a3564cad3adeb5fb", "ecpm": "30"},                                                   //, "ecpm": "30"
			"banner": {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "62c9829a07eb4731b7814549d299dd7f", "posIdTwo": "e5400ade28164158ab2d37b92c5f8ba7", "ecpm": "30"}}}, //, "ecpm": "30"
		{Platform: "22", AdsAll: map[string]map[string]string{
			"vedio":  {"appId": "10959", "posId": "60670", "ecpm": "30"},                      //, "ecpm": "30"it
			"banner": {"appId": "10959", "posId": "60850", "posIdTwo": "60850", "ecpm": "30"}, //, "ecpm": "30"
		}},
	}

	// var BuildVersion string
	// 优量汇 1
	// 小米 15
	// oppo 16
	// vivo 21
	// 华为 24
	// 视频 //插屏 //banner
	// fmt.Println("os.Getenv(BUILD_VERSION):----------", os.Getenv("BuildVersion"))

	if MY_ENV == "dev" {
		SdkAll = []models.AdsPlatform{
			// {Platform: "0", AdsAll: map[string]map[string]string{
			// 	"vedio": {"appId": "10959", "posId": "61161", "victory": "4", "eventType": "1"}, //, "victory": "1", "eventType": "2"
			// 	// "banner": {"appId": "10959", "posId": "60850"},   //, "victory": "1"
			// 	"insert": {"appId": "10959", "posId": "61162", "victory": "4", "eventType": "1"}}}, //, "victory": "1", "eventType": "2"
			// {Platform: "0", AdsAll: map[string]map[string]string{
			// 	"vedio": {"appId": "10959", "posId": "61148", "victory": "3", "eventType": "2"},
			// 	// "banner": {"appId": "10959", "posId": "60850"},
			// 	"insert": {"appId": "10959", "posId": "61147", "victory": "3", "eventType": "2"}}},
			// {Platform: "0", AdsAll: map[string]map[string]string{
			// 	"vedio": {"appId": "10959", "posId": "61174", "victory": "2", "eventType": "3"},
			// 	// "banner": {"appId": "10959", "posId": "60850"},
			// 	"insert": {"appId": "10959", "posId": "61173", "victory": "2", "eventType": "3"}}},
			{Platform: "0", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "10959", "posId": "61237"},
				"banner": {"appId": "10959", "posId": "61239"},
				// "insert": {"appId": "10959", "posId": "61161", "victory": "4"},
			}},
			{Platform: "1", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "1208226843", "posId": "5183671505119675"},
				"banner": {"appId": "1208226843", "posId": "7153677595918883"}}},
			{Platform: "15", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "2882303761520330793", "posId": "132d2eb86e0a3503138351f6aa455a7d", "ecpm": "30"},                                                   //, "ecpm": "30"
				"banner": {"appId": "2882303761520330793", "posId": "9b8be0b21609d5bf896452731b5607b0", "posIdTwo": "9b8be0b21609d5bf896452731b5607b0", "ecpm": "30"}}}, //, "ecpm": "30"
			{Platform: "16", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "31965111", "posId": "2047088", "ecpm": "30"},                          //, "ecpm": "30"
				"banner": {"appId": "31965111", "posId": "2047091", "posIdTwo": "2047091", "ecpm": "30"}}}, //, "ecpm": "30"},
			// {Platform: "21", AdsAll: map[string]map[string]string{
			// 	"vedio":  {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "f30766b2f9c34dc8a3564cad3adeb5fb", "ecpm": "30"},                                                   //, "ecpm": "30"
			// 	"banner": {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "62c9829a07eb4731b7814549d299dd7f", "posIdTwo": "e5400ade28164158ab2d37b92c5f8ba7", "ecpm": "30"}}}, //, "ecpm": "30"
			// {Platform: "22", AdsAll: map[string]map[string]string{
			// 	"vedio":  {"appId": "10959", "posId": "60670", "ecpm": "30"},                      //, "ecpm": "30"it
			// 	"banner": {"appId": "10959", "posId": "60850", "posIdTwo": "60850", "ecpm": "30"}, //, "ecpm": "30"
			// }},
		}
	}

	if MY_ENV == "test" {
		SdkAll = []models.AdsPlatform{
			// {Platform: "0", AdsAll: map[string]map[string]string{
			// 	"vedio": {"appId": "10959", "posId": "61161", "victory": "4", "eventType": "1"}, //, "victory": "1", "eventType": "2"
			// 	// "banner": {"appId": "10959", "posId": "60850"},   //, "victory": "1"
			// 	"insert": {"appId": "10959", "posId": "61162", "victory": "4", "eventType": "1"}}}, //, "victory": "1", "eventType": "2"
			// {Platform: "0", AdsAll: map[string]map[string]string{
			// 	"vedio": {"appId": "10959", "posId": "61148", "victory": "3", "eventType": "2"},
			// 	// "banner": {"appId": "10959", "posId": "60850"},
			// 	"insert": {"appId": "10959", "posId": "61147", "victory": "3", "eventType": "2"}}},
			// {Platform: "0", AdsAll: map[string]map[string]string{
			// 	"vedio": {"appId": "10959", "posId": "61174", "victory": "2", "eventType": "3"},
			// 	// "banner": {"appId": "10959", "posId": "60850"},
			// 	"insert": {"appId": "10959", "posId": "61173", "victory": "2", "eventType": "3"}}},
			// 优量汇 1
			// 小米 15
			// oppo 16
			// vivo 21
			// 华为 24
			// 视频 //插屏 //banner
			{Platform: "0", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "10959", "posId": "61237"},
				"banner": {"appId": "10959", "posId": "61239"},
				// "insert": {"appId": "10959", "posId": "61161", "victory": "4"},
			}},
			{Platform: "1", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "1208226843", "posId": "2183798374345080"},
				"banner": {"appId": "1208226843", "posId": "2183495324547190"}}},
			{Platform: "15", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "2882303761520330793", "posId": "1b968358f7573fbc72dfaacd886e08fe", "ecpm": "30"},                                                   //, "ecpm": "30"
				"banner": {"appId": "2882303761520330793", "posId": "ee22328ef39da0182f01354671fbfd94", "posIdTwo": "ee22328ef39da0182f01354671fbfd94", "ecpm": "30"}}}, //, "ecpm": "30"
			{Platform: "16", AdsAll: map[string]map[string]string{
				"vedio":  {"appId": "31965111", "posId": "2069765", "ecpm": "30"},                          //, "ecpm": "30"
				"banner": {"appId": "31965111", "posId": "2069751", "posIdTwo": "2069751", "ecpm": "30"}}}, //, "ecpm": "30"},
			// {Platform: "21", AdsAll: map[string]map[string]string{
			// 	"vedio":  {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "f30766b2f9c34dc8a3564cad3adeb5fb", "ecpm": "30"},                                                   //, "ecpm": "30"
			// 	"banner": {"appId": "2a9bedfe3a9b42e5b683cbad28d8f24a", "posId": "62c9829a07eb4731b7814549d299dd7f", "posIdTwo": "e5400ade28164158ab2d37b92c5f8ba7", "ecpm": "30"}}}, //, "ecpm": "30"
			// {Platform: "22", AdsAll: map[string]map[string]string{
			// 	"vedio":  {"appId": "10959", "posId": "60670", "ecpm": "30"},                      //, "ecpm": "30"it
			// 	"banner": {"appId": "10959", "posId": "60850", "posIdTwo": "60850", "ecpm": "30"}, //, "ecpm": "30"
			// }},
		}
	}
	return SdkAll
}
