package playlet

import (
	"context"
	"database/sql"
	"errors"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/playlet/repositories"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

type TeenService struct {
	repository *repositories.TeenRepository
}

func NewTeenService(db *sql.DB) *TeenService {
	repository := repositories.NewTeenRepository(db)
	return &TeenService{repository}
}

func (s *TeenService) ConfirmPopup(ctx context.Context, req *models.TeenPopupConfirmRequest) (res models.ComplianceStatusResponse, err error) {
	userId := req.UserId.String()
	deviceId := req.DeviceId
	if userId == "" {
		err = errors.New("user_id不能为空")
		return
	}
	if deviceId == "" {
		err = errors.New("device_id不能为空")
		return
	}
	if err = s.checkAgreement(ctx, userId, deviceId); err != nil {
		return
	}

	if err = s.repository.ConfirmPopup(ctx, userId, deviceId); err != nil {
		return
	}
	res, err = s.status(ctx, userId, deviceId)
	return
}

func (s *TeenService) Enable(ctx context.Context, req *models.TeenEnableRequest) (res models.ComplianceStatusResponse, err error) {
	userId := req.UserId.String()
	deviceId := req.DeviceId
	if userId == "" {
		err = errors.New("user_id不能为空")
		return
	}
	if deviceId == "" {
		err = errors.New("device_id不能为空")
		return
	}
	if req.Password == "" {
		err = errors.New("password不能为空")
		return
	}
	if req.ConfirmPassword == "" {
		err = errors.New("confirm_password不能为空")
		return
	}
	if !isFourDigitPassword(req.Password) {
		err = errors.New("密码必须是4位数字")
		return
	}
	if req.Password != req.ConfirmPassword {
		err = errors.New("两次密码不一致")
		return
	}
	if err = s.checkAgreement(ctx, userId, deviceId); err != nil {
		return
	}

	var passwordHash []byte
	passwordHash, err = bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return
	}
	if err = s.repository.Enable(ctx, userId, deviceId, string(passwordHash)); err != nil {
		return
	}
	res, err = s.status(ctx, userId, deviceId)
	return
}

func (s *TeenService) Disable(ctx context.Context, req *models.TeenDisableRequest) (res models.ComplianceStatusResponse, err error) {
	userId := req.UserId.String()
	deviceId := req.DeviceId
	if userId == "" {
		err = errors.New("user_id不能为空")
		return
	}
	if deviceId == "" {
		err = errors.New("device_id不能为空")
		return
	}
	if req.Password == "" {
		err = errors.New("password不能为空")
		return
	}

	var status models.UserComplianceStatus
	var exists bool
	status, exists, err = s.repository.Detail(ctx, userId, deviceId)
	if err != nil {
		return
	}
	if !exists || !status.TeenModeEnabled {
		err = errors.New("青少年模式未开启")
		return
	}
	if status.TeenPasswordHash == "" {
		err = errors.New("青少年模式密码未设置")
		return
	}
	if err = bcrypt.CompareHashAndPassword([]byte(status.TeenPasswordHash), []byte(req.Password)); err != nil {
		err = errors.New("密码错误")
		return
	}

	if err = s.repository.Disable(ctx, userId, deviceId); err != nil {
		return
	}
	res, err = s.status(ctx, userId, deviceId)
	return
}

func (s *TeenService) checkAgreement(ctx context.Context, userId string, deviceId string) error {
	status, exists, err := s.repository.Detail(ctx, userId, deviceId)
	if err != nil {
		return err
	}
	if !exists || !isAgreementEffective(status) {
		return errors.New("请先同意用户协议和隐私协议")
	}
	return nil
}

func (s *TeenService) status(ctx context.Context, userId string, deviceId string) (models.ComplianceStatusResponse, error) {
	status, exists, err := s.repository.Detail(ctx, userId, deviceId)
	if err != nil {
		return models.ComplianceStatusResponse{}, err
	}
	return buildComplianceStatusResponse(status, exists), nil
}

func isFourDigitPassword(password string) bool {
	ok, _ := regexp.MatchString(`^\d{4}$`, password)
	return ok
}
