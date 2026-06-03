package models

type Req struct {
	Id                     string `json:"id"`
	Reqid                  string `json:"reqid"`
	AppId                  string `json:"app_id"`
	PosName                string `json:"pos_name"`
	EventType              string `json:"event_type"`
	PosId                  string `json:"pos_id"`
	PAppId                 string `json:"p_app_id"`
	PPosId                 string `json:"p_pos_id"`
	Channel                string `json:"channel"`
	AppName                string `json:"app_name"`
	AppBundle              string `json:"app_bundle"`
	Os                     string `json:"os"`
	Osv                    string `json:"osv"`
	DidMd5                 string `json:"did_md5"`
	Imei                   string `json:"imei"`
	ImeiMd5                string `json:"imei_md5"`
	AndroidId              string `json:"android_id"`
	AndroidIdMd5           string `json:"android_id_md5"`
	Idfa                   string `json:"idfa"`
	IdfaMd5                string `json:"idfa_md5"`
	Ip                     string `json:"ip"`
	Ua                     string `json:"ua"`
	Oaid                   string `json:"oaid"`
	Model                  string `json:"model"`
	Manufacturer           string `json:"manufacturer"`
	ScreenWidth            int    `json:"screen_width"`
	ScreenHeight           int    `json:"screen_height"`
	AppstoreVersion        string `json:"appstore_version"`
	HmsVersion             string `json:"hms_version"`
	DeviceType             string `json:"device_type"`
	ConnectType            string `json:"connect_type"`
	Carrier                string `json:"carrier"`
	DownReqNum             int    `json:"down_req_num"`
	DownRespNum            int    `json:"down_resp_num"`
	DownCostTime           int    `json:"down_cost_time"`
	UpReqTime              int    `json:"up_req_time"`
	UpReqNum               int    `json:"up_req_num"`
	UpRespTime             int    `json:"up_resp_time"`
	UpRespNum              int    `json:"up_resp_num"`
	UpRespOkNum            int    `json:"up_resp_ok_num"`
	UpCostTime             int    `json:"up_cost_time"`
	Ecpm                   int    `json:"ecpm"`
	InternalCode           int    `json:"internal_code"`
	UpRespCode             int    `json:"up_resp_code"`
	UpPriceReportWinNum    int    `json:"up_price_report_win_num"`
	UpPriceReportFailedNum int    `json:"up_price_report_failed_num"`
	IsWin                  int    `json:"is_win"`
	FloorPrice             int    `json:"floor_price"`
	FinalPrice             int    `json:"final_price"`
	UpPrice                int    `json:"up_price"`
	UpRespFailedNum        int    `json:"up_resp_failed_num"`
	Bitcode                int8   `json:"bitcode"`
	IsReportIdfa           int    `json:"is_report_idfa"`
	IsReportCaid           int    `json:"is_report_caid"`
	IsReportIosElement     int    `json:"is_report_ios_element"`
	Advertising            string `json:"advertising"`
	PlatformVersionName    string `json:"platform_version_name"`
	PlatformVersionCode    string `json:"platform_version_code"`
	AppVersion             string `json:"app_version"`
	IsFill                 string `json:"is_fill"`
	PAdId                  string `json:"p_ad_id"`
	PAdName                string `json:"p_ad_name"`
	PosType                string `json:"pos_type"`
	// AppName             int    `json:"app_name"`
	// AppBundle           string `json:"app_bundle"`
	// Dd                     string `json:"dd"`
	// Hh                     string `json:"hh"`
	// Mm                     string `json:"mm"`
	// ReportTime timestamptz `json:"report_time"` DEFAULT now()
}
type Win struct {
	Id                  string `json:"id"`
	Reqid               string `json:"reqid"`
	Tagid               string `json:"tagid"`
	AppId               string `json:"app_id"`
	PosId               string `json:"pos_id"`
	PosName             string `json:"pos_name"`
	EventType           string `json:"event_type"`
	PAppId              string `json:"p_app_id"`
	PPosId              string `json:"p_pos_id"`
	Ecpm                int    `json:"ecpm"`
	WinPrice            int    `json:"win_price"`
	Adid                string `json:"adid"`
	Channel             string `json:"channel"`
	AndroidId           string `json:"android_id"`
	Advertising         string `json:"advertising"`
	PlatformVersionName string `json:"platform_version_name"`
	PlatformVersionCode string `json:"platform_version_code"`
	AppVersion          string `json:"app_version"`
	AppName             string `json:"app_name"`
	AppBundle           string `json:"app_bundle"`
	// Dd       string `json:"dd"`
	// Hh       string `json:"hh"`
	// Mm       string `json:"mm"`
	// ReportTime timestamptz `json:"report_time"` DEFAULT now()
}
type Exp struct {
	Id                  string `json:"id"`
	Reqid               string `json:"reqid"`
	AppId               string `json:"app_id"`
	AppType             int    `json:"app_type"`
	PosId               string `json:"pos_id"`
	PosName             string `json:"pos_name"`
	EventType           string `json:"event_type"`
	PAppId              string `json:"p_app_id"`
	PAppType            int    `json:"p_app_type"`
	PPosId              string `json:"p_pos_id"`
	Channel             string `json:"channel"`
	AppName             string `json:"app_name"`
	AppBundle           string `json:"app_bundle"`
	Os                  string `json:"os"`
	Osv                 string `json:"osv"`
	DidMd5              string `json:"did_md5"`
	Imei                string `json:"imei"`
	ImeiMd5             string `json:"imei_md5"`
	AndroidId           string `json:"android_id"`
	AndroidIdMd5        string `json:"android_id_md5"`
	Idfa                string `json:"idfa"`
	IdfaMd5             string `json:"idfa_md5"`
	Ip                  string `json:"ip"`
	Ua                  string `json:"ua"`
	Oaid                string `json:"oaid"`
	Model               string `json:"model"`
	Manufacturer        string `json:"manufacturer"`
	WrongOsvInUa        int    `json:"wrong_osv_in_ua"`
	WrongModelInUa      int    `json:"wrong_model_in_ua"`
	FloorPrice          int    `json:"floor_price"`
	FinalPrice          int    `json:"final_price"`
	Ecpm                int    `json:"ecpm"`
	ExpTime             int64  `json:"exp_time"`
	MgDealId            string `json:"mg_deal_id"`
	Adid                string `json:"adid"`
	OaidMd5             string `json:"oaid_md5"`
	CaidMulti           string `json:"caid_multi"`
	SdkVersion          string `json:"sdk_version"`
	SupplyEcpm          int    `json:"supply_ecpm"`
	ConnectType         int    `json:"connect_type"`
	Carrier             int    `json:"carrier"`
	Advertising         string `json:"advertising"`
	PlatformVersionName string `json:"platform_version_name"`
	PlatformVersionCode string `json:"platform_version_code"`
	AppVersion          string `json:"app_version"`
	// AppName             int    `json:"app_name"`
	// AppBundle           string `json:"app_bundle"`
	// Dd             string `json:"dd"`
	// Hh             string `json:"hh"`
	// Mm             string `json:"mm"`
	// ReportTime timestamp `json:"report_time"` with time zone  default now()

}
type Clk struct {
	Id                    string `json:"id"`
	Reqid                 string `json:"reqid"`
	AppId                 string `json:"app_id"`
	AppType               int    `json:"app_type"`
	PosId                 string `json:"pos_id"`
	PosName               string `json:"pos_name"`
	EventType             string `json:"event_type"`
	PAppId                string `json:"p_app_id"`
	PAppType              int    `json:"p_app_type"`
	PPosId                string `json:"p_pos_id"`
	Channel               string `json:"channel"`
	AppName               string `json:"app_name"`
	AppBundle             string `json:"app_bundle"`
	Os                    string `json:"os"`
	Osv                   string `json:"osv"`
	DidMd5                string `json:"did_md5"`
	Imei                  string `json:"imei"`
	ImeiMd5               string `json:"imei_md5"`
	AndroidId             string `json:"android_id"`
	AndroidIdMd5          string `json:"android_id_md5"`
	Idfa                  string `json:"idfa"`
	IdfaMd5               string `json:"idfa_md5"`
	Ip                    string `json:"ip"`
	Ua                    string `json:"ua"`
	Oaid                  string `json:"oaid"`
	Model                 string `json:"model"`
	Manufacturer          string `json:"manufacturer"`
	WrongOsvInUa          int    `json:"wrong_osv_in_ua"`
	WrongModelInUa        int    `json:"wrong_model_in_ua"`
	ReqWidth              string `json:"req_width"`
	ReqHeight             string `json:"req_height"`
	Width                 string `json:"width"`
	Height                string `json:"height"`
	DownX                 string `json:"down_x"`
	DownY                 string `json:"down_y"`
	UpX                   string `json:"up_x"`
	UpY                   string `json:"up_y"`
	FloorPrice            int    `json:"floor_price"`
	FinalPrice            int    `json:"final_price"`
	Ecpm                  int    `json:"ecpm"`
	ClkTime               int8   `json:"clk_time"`
	Sld                   string `json:"sld"`
	IsServerSld           int    `json:"is_server_sld"`
	IsServerReplaceXy     int    `json:"is_server_replace_xy"`
	IsLogicPixel          int    `json:"is_logic_pixel"`
	MgDealId              string `json:"mg_deal_id"`
	Adid                  string `json:"adid"`
	OaidMd5               string `json:"oaid_md5"`
	CaidMulti             string `json:"caid_multi"`
	SdkVersion            string `json:"sdk_version"`
	IsSkipReport          int    `json:"is_skip_report"`
	ConnectType           int    `json:"connect_type"`
	Carrier               int    `json:"carrier"`
	Dpi                   string `json:"dpi"`
	ClickpointType        int    `json:"clickpoint_type"`
	ClickpointReplaceType int    `json:"clickpoint_replace_type"`
	Xdpi                  string `json:"xdpi"`
	Advertising           string `json:"advertising"`
	PlatformVersionName   string `json:"platform_version_name"`
	PlatformVersionCode   string `json:"platform_version_code"`
	AppVersion            string `json:"app_version"`
	// AppName             int    `json:"app_name"`
	// AppBundle           string `json:"app_bundle"`
	// Dd                string `json:"dd"`
	// Hh                string `json:"hh"`
	// Mm                string `json:"mm"`
	// ReportTime timestamptz `json:"report_time"` DEFAULT now()

}
