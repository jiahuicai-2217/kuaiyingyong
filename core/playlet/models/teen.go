package models

type TeenPopupConfirmRequest struct {
	UserId   StringID `json:"user_id" form:"user_id"`
	DeviceId string   `json:"device_id" form:"device_id"`
}

type TeenEnableRequest struct {
	UserId          StringID `json:"user_id" form:"user_id"`
	DeviceId        string   `json:"device_id" form:"device_id"`
	Password        string   `json:"password" form:"password"`
	ConfirmPassword string   `json:"confirm_password" form:"confirm_password"`
}

type TeenDisableRequest struct {
	UserId   StringID `json:"user_id" form:"user_id"`
	DeviceId string   `json:"device_id" form:"device_id"`
	Password string   `json:"password" form:"password"`
}
