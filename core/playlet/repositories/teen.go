package repositories

import (
	"context"
	"database/sql"
	"mh_playlet_server/core/playlet/models"
)

type TeenRepository struct {
	db *sql.DB
}

func NewTeenRepository(db *sql.DB) *TeenRepository {
	return &TeenRepository{db}
}

func (r *TeenRepository) Detail(ctx context.Context, userId string, deviceId string) (status models.UserComplianceStatus, exists bool, err error) {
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

func (r *TeenRepository) ConfirmPopup(ctx context.Context, userId string, deviceId string) (err error) {
	sqlString := `
		insert into playlet_server.user_compliance_status
			(
				user_id,
				device_id,
				teen_popup_shown,
				teen_popup_confirmed_at
			)
		values
			(
				?,
				?,
				1,
				now()
			)
		on duplicate key update
			teen_popup_shown = 1,
			teen_popup_confirmed_at = now()
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, userId, deviceId)
	return
}

func (r *TeenRepository) Enable(ctx context.Context, userId string, deviceId string, passwordHash string) (err error) {
	sqlString := `
		insert into playlet_server.user_compliance_status
			(
				user_id,
				device_id,
				teen_popup_shown,
				teen_mode_enabled,
				teen_password_hash,
				teen_mode_enabled_at
			)
		values
			(
				?,
				?,
				1,
				1,
				?,
				now()
			)
		on duplicate key update
			teen_popup_shown = 1,
			teen_mode_enabled = 1,
			teen_password_hash = values(teen_password_hash),
			teen_mode_enabled_at = now()
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, userId, deviceId, passwordHash)
	return
}

func (r *TeenRepository) Disable(ctx context.Context, userId string, deviceId string) (err error) {
	sqlString := `
		update
			playlet_server.user_compliance_status
		set
			teen_mode_enabled = 0,
			teen_mode_disabled_at = now()
		where
			user_id = ?
			and device_id = ?
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, userId, deviceId)
	return
}
