package repositories

import (
	"context"
	"database/sql"
	"mh_playlet_server/core/playlet/models"
)

type ComplianceRepository struct {
	db *sql.DB
}

func NewComplianceRepository(db *sql.DB) *ComplianceRepository {
	return &ComplianceRepository{db}
}

type complianceScanner interface {
	Scan(dest ...interface{}) error
}

// 把 SQL 查询结果转换成 models.UserComplianceStatus结构体
func scanUserComplianceStatus(scanner complianceScanner) (status models.UserComplianceStatus, err error) {
	var agreementAgreed int
	var teenPopupShown int
	var teenModeEnabled int
	var agreementAgreedAt sql.NullTime
	var teenPopupConfirmedAt sql.NullTime
	var teenModeEnabledAt sql.NullTime
	var teenModeDisabledAt sql.NullTime
	var createdAt sql.NullTime
	var updatedAt sql.NullTime

	err = scanner.Scan(
		&status.Id,
		&status.UserId,
		&status.DeviceId,
		&agreementAgreed,
		&status.AgreementVersion,
		&agreementAgreedAt,
		&teenPopupShown,
		&teenPopupConfirmedAt,
		&teenModeEnabled,
		&status.TeenPasswordHash,
		&teenModeEnabledAt,
		&teenModeDisabledAt,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return
	}

	status.AgreementAgreed = agreementAgreed == 1
	status.TeenPopupShown = teenPopupShown == 1
	status.TeenModeEnabled = teenModeEnabled == 1

	if agreementAgreedAt.Valid {
		status.AgreementAgreedAt = &agreementAgreedAt.Time
	}
	if teenPopupConfirmedAt.Valid {
		status.TeenPopupConfirmedAt = &teenPopupConfirmedAt.Time
	}
	if teenModeEnabledAt.Valid {
		status.TeenModeEnabledAt = &teenModeEnabledAt.Time
	}
	if teenModeDisabledAt.Valid {
		status.TeenModeDisabledAt = &teenModeDisabledAt.Time
	}
	if createdAt.Valid {
		status.CreatedAt = &createdAt.Time
	}
	if updatedAt.Valid {
		status.UpdatedAt = &updatedAt.Time
	}
	return
}

func complianceSelectSQL() string {
	return `
			select
				id,
				user_id,
				device_id,
				agreement_agreed,
				agreement_version,
				agreement_agreed_at,
				teen_popup_shown,
				teen_popup_confirmed_at,
				teen_mode_enabled,
				teen_password_hash,
				teen_mode_enabled_at,
				teen_mode_disabled_at,
				created_at,
				updated_at
			from
				playlet_server.user_compliance_status
			where
				user_id = ?
				and device_id = ?
		`
}

func complianceSelectByDeviceSQL() string {
	return `
			select
				id,
				user_id,
				device_id,
				agreement_agreed,
				agreement_version,
				agreement_agreed_at,
				teen_popup_shown,
				teen_popup_confirmed_at,
				teen_mode_enabled,
				teen_password_hash,
				teen_mode_enabled_at,
				teen_mode_disabled_at,
				created_at,
				updated_at
			from
				playlet_server.user_compliance_status
			where
				device_id = ?
			order by
				updated_at desc,
				id desc
			limit 1
		`
}

func (r *ComplianceRepository) Detail(ctx context.Context, userId string, deviceId string) (status models.UserComplianceStatus, exists bool, err error) {
	stmt, err := r.db.Prepare(complianceSelectSQL())
	if err != nil {
		return
	}
	defer stmt.Close()

	status, err = scanUserComplianceStatus(stmt.QueryRowContext(ctx, userId, deviceId))
	if err == sql.ErrNoRows {
		err = nil
		return
	}
	if err != nil {
		return
	}
	exists = true
	return
}

func (r *ComplianceRepository) DetailByDevice(ctx context.Context, deviceId string) (status models.UserComplianceStatus, exists bool, err error) {
	stmt, err := r.db.Prepare(complianceSelectByDeviceSQL())
	if err != nil {
		return
	}
	defer stmt.Close()

	status, err = scanUserComplianceStatus(stmt.QueryRowContext(ctx, deviceId))
	if err == sql.ErrNoRows {
		err = nil
		return
	}
	if err != nil {
		return
	}
	exists = true
	return
}

func (r *ComplianceRepository) Agree(ctx context.Context, userId string, deviceId string, agreementVersion string) (err error) {
	sqlString := `
			insert into playlet_server.user_compliance_status
				(
					user_id,
					device_id,
					agreement_agreed,
					agreement_version,
					agreement_agreed_at
				)
			values
				(
					?,
					?,
					1,
					?,
					now()
				)
			on duplicate key update
				agreement_agreed = 1,
				agreement_version = values(agreement_version),
				agreement_agreed_at = now()
		`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, userId, deviceId, agreementVersion)
	return
}
