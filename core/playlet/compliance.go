package playlet

import (
	"context"
	"database/sql"
	"errors"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/playlet/repositories"
	"strconv"

	"github.com/redis/go-redis/v9"
)

const (
	CurrentAgreementVersion = "1.0.0"
)

type ComplianceService struct {
	repository     *repositories.ComplianceRepository
	userRepository *repositories.UserRepository
}

func NewComplianceService(db *sql.DB, redis *redis.Client) *ComplianceService {
	repository := repositories.NewComplianceRepository(db)
	userRepository := repositories.NewUserRepository(db, redis)
	return &ComplianceService{repository, userRepository}
}

func (s *ComplianceService) Status(ctx context.Context, req *models.ComplianceStatusRequest) (res models.ComplianceStatusResponse, err error) {
	userId := req.UserId.String()
	deviceId := req.DeviceId
	if deviceId == "" {
		err = errors.New("device_id不能为空")
		return
	}

	var status models.UserComplianceStatus
	var exists bool
	if userId != "" {
		status, exists, err = s.repository.Detail(ctx, userId, deviceId)
	} else {
		status, exists, err = s.repository.DetailByDevice(ctx, deviceId)
	}
	if err != nil {
		return
	}

	res = buildComplianceStatusResponse(status, exists)
	return
}

func (s *ComplianceService) Agree(ctx context.Context, req *models.ComplianceAgreeRequest) (res models.ComplianceStatusResponse, err error) {
	userId := req.UserId.String()
	deviceId := req.DeviceId
	if deviceId == "" {
		err = errors.New("device_id不能为空")
		return
	}
	if !req.AgreementChecked {
		err = errors.New("请先勾选同意用户协议和隐私政策")
		return
	}
	if req.AgreementVersion == "" {
		req.AgreementVersion = CurrentAgreementVersion
	}

	if userId == "" {
		user := &models.User{
			Device:      deviceId,
			Mac:         req.Mac,
			Advertising: req.Advertising,
			User:        req.User,
		}
		if user.User == "" {
			user.User = deviceId
		}

		var createdUser models.User
		createdUser, err = s.userRepository.EnsureByDevice(ctx, user)
		if err != nil {
			return
		}
		userId = strconv.FormatInt(createdUser.UserId, 10)
	}

	if err = s.repository.Agree(ctx, userId, deviceId, req.AgreementVersion); err != nil {
		return
	}

	status, exists, err := s.repository.Detail(ctx, userId, deviceId)
	if err != nil {
		return
	}
	res = buildComplianceStatusResponse(status, exists)
	return
}

func buildComplianceStatusResponse(status models.UserComplianceStatus, exists bool) models.ComplianceStatusResponse {
	res := models.ComplianceStatusResponse{
		AgreementVersion: CurrentAgreementVersion,
	}
	if !exists {
		res.NeedAgreementPopup = true
		res.NeedPrivacyPopup = true
		return res
	}

	res.UserId = status.UserId
	res.AgreementAgreed = isAgreementEffective(status)
	res.TeenPopupShown = status.TeenPopupShown
	res.TeenModeEnabled = status.TeenModeEnabled

	res.NeedAgreementPopup = !res.AgreementAgreed
	res.NeedPrivacyPopup = res.NeedAgreementPopup
	if !res.NeedAgreementPopup && !status.TeenPopupShown {
		res.NeedTeenPopup = true
	}
	return res
}

func isAgreementEffective(status models.UserComplianceStatus) bool {
	return status.AgreementAgreed &&
		status.AgreementVersion == CurrentAgreementVersion
}
