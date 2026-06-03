package models

import (
	"bytes"
	"encoding/json"
	"time"
)

type StringID string

func (s StringID) String() string {
	return string(s)
}

func (s *StringID) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		*s = ""
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err == nil {
		*s = StringID(value)
		return nil
	}

	*s = StringID(string(data))
	return nil
}

type UserComplianceStatus struct {
	Id                   int64
	UserId               string
	DeviceId             string
	AgreementAgreed      bool
	AgreementVersion     string
	AgreementAgreedAt    *time.Time
	TeenPopupShown       bool
	TeenPopupConfirmedAt *time.Time
	TeenModeEnabled      bool
	TeenPasswordHash     string
	TeenModeEnabledAt    *time.Time
	TeenModeDisabledAt   *time.Time
	CreatedAt            *time.Time
	UpdatedAt            *time.Time
}

type ComplianceStatusRequest struct {
	UserId   StringID `json:"user_id" form:"user_id"`
	DeviceId string   `json:"device_id" form:"device_id"`
}

type ComplianceAgreeRequest struct {
	UserId           StringID `json:"user_id" form:"user_id"`
	DeviceId         string   `json:"device_id" form:"device_id"`
	Mac              string   `json:"mac" form:"mac"`
	Advertising      string   `json:"advertising" form:"advertising"`
	User             string   `json:"user" form:"user"`
	AgreementVersion string   `json:"agreement_version" form:"agreement_version"`
	AgreementChecked bool     `json:"agreement_checked" form:"agreement_checked"`
}

type ComplianceStatusResponse struct {
	UserId             string `json:"user_id"`
	AgreementAgreed    bool   `json:"agreement_agreed"`
	NeedAgreementPopup bool   `json:"need_agreement_popup"`
	NeedPrivacyPopup   bool   `json:"need_privacy_popup"`
	NeedTeenPopup      bool   `json:"need_teen_popup"`
	TeenPopupShown     bool   `json:"teen_popup_shown"`
	TeenModeEnabled    bool   `json:"teen_mode_enabled"`
	AgreementVersion   string `json:"agreement_version"`
}
