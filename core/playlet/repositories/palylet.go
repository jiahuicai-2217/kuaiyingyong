package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/utils/constant"
	"time"

	"github.com/redis/go-redis/v9"
)

type PlayletRepository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewPlayletRepository(db *sql.DB, redis *redis.Client) *PlayletRepository {
	return &PlayletRepository{db, redis}
}

func (r *PlayletRepository) PlayletDetail(ctx context.Context, refreshCache bool) (playlets []models.Playlet, err error) {
	cacheKey := constant.MH_PLAYLET_PLAYLET_ALL
	var cacheString string
	if !refreshCache {
		log.Println(cacheString)
		// if cacheString, err = r.redis.Get(ctx, cacheKey).Result(); err == nil {
		// 	err = json.Unmarshal([]byte(cacheString), &playlets)
		// 	if err == nil && len(playlets) > 0 {
		// 		log.Println("Get Books all list from redis")
		// 		return
		// 	}
		// }
	}
	sqlString := `
		select
			playlet_id,
			title,
			description,
			playlet_bg,
			playlet_total,
			is_new_playlet,
			is_over_playlet,
			first_link,
			created_time,
			updated_time
		from
		    playlet_server.playlet 
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return
	}

	defer rows.Close()

	for rows.Next() {
		var playlet models.Playlet
		if err = rows.Scan(
			&playlet.PlayletId,
			&playlet.Title,
			&playlet.Description,
			&playlet.PlayletBg,
			&playlet.PlayletTotal,
			&playlet.IsNewPlaylet,
			&playlet.IsOverPlaylet,
			&playlet.FirstLink,
			&playlet.CreatedTime,
			&playlet.UpdatedTime,
		); err != nil {
			return
		}

		playlets = append(playlets, playlet)
	}
	if err = rows.Close(); err != nil {
		return
	}
	if err = rows.Err(); err != nil {
		return
	}

	if cacheBytes, err := json.Marshal(playlets); err == nil {
		log.Println("Save Books all list to redis")
		r.redis.Set(ctx, cacheKey, cacheBytes, 1*time.Hour).Result()
	}

	return
}

func (r *PlayletRepository) PlayletChapterDetail(ctx context.Context, m *map[string]interface{}, refreshCache bool) (playletChapters []models.PlayletChapter, err error) {
	// cacheKey := fmt.Sprintf(rediskeys.MH_READER_BOOKS_LIST, playletId)

	// if !refreshCache {
	// 	if cacheString, err := r.redis.Get(ctx, cacheKey).Result(); err == nil {
	// 		err = json.Unmarshal([]byte(cacheString), &books)
	// 		if err == nil && len(books) > 0 {
	// 			log.Println("Get Books List from redis:", playletId)
	// 			return books, nil
	// 		}
	// 	}
	// }

	sqlString := `
		select
			playlet_chapter_id,
			playlet_id,
			playlet_chapter_number,
			title,
			description,
			playlet_bg,
			series,
			playlet_link,
			playlet_lock,
			created_time,
			updated_time
		from
			playlet_server.playlet_chapter 
		where
			playlet_id = ?
		order by
			playlet_chapter_number
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	rows, err := stmt.Query((*m)["playletId"])
	if err != nil {
		return
	}

	defer rows.Close()

	for rows.Next() {
		var playletChapter models.PlayletChapter
		if err = rows.Scan(
			&playletChapter.PlayletChapterId,
			&playletChapter.PlayletId,
			&playletChapter.PlayletChapterNumber,
			&playletChapter.Title,
			&playletChapter.Description,
			&playletChapter.PlayletBg,
			&playletChapter.Series,
			&playletChapter.PlayletLink,
			&playletChapter.PlayletLock,
			&playletChapter.CreatedTime,
			&playletChapter.UpdatedTime,
		); err != nil {
			return
		}

		playletChapters = append(playletChapters, playletChapter)
	}
	if err = rows.Close(); err != nil {
		return
	}
	if err = rows.Err(); err != nil {
		return
	}
	return
}

func (r *PlayletRepository) PlayletChapterLastDetail(ctx context.Context, m *map[string]interface{}, refreshCache bool) (playletChapter models.PlayletChapter, err error) {

	sqlString := `
		select
			playlet_chapter_id,
			playlet_id,
			playlet_chapter_number,
			title,
			description,
			playlet_bg,
			series,
			playlet_link,
			playlet_lock,
			created_time,
			updated_time
		from
			playlet_server.playlet_chapter 
		where
			playlet_id = ?
		order by
			playlet_chapter_number DESC
		limit 1
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	row := stmt.QueryRow((*m)["playletId"])

	err = row.Scan(
		&playletChapter.PlayletChapterId,
		&playletChapter.PlayletId,
		&playletChapter.PlayletChapterNumber,
		&playletChapter.Title,
		&playletChapter.Description,
		&playletChapter.PlayletBg,
		&playletChapter.Series,
		&playletChapter.PlayletLink,
		&playletChapter.PlayletLock,
		&playletChapter.CreatedTime,
		&playletChapter.UpdatedTime,
	)
	return
}

func (r *PlayletRepository) GetUserPlayletChapter(ctx context.Context, m *map[string]interface{}, refreshCache bool) (playletUser models.PlayletUser, err error) {
	// cacheKey := fmt.Sprintf(rediskeys.MH_READER_BOOKS_LIST, playletId)

	// if !refreshCache {
	// 	if cacheString, err := r.redis.Get(ctx, cacheKey).Result(); err == nil {
	// 		err = json.Unmarshal([]byte(cacheString), &books)
	// 		if err == nil && len(books) > 0 {
	// 			log.Println("Get Books List from redis:", playletId)
	// 			return books, nil
	// 		}
	// 	}
	// }

	sqlString := `
		select
			id,
			user_id,
			playlet_unlock
		from
			playlet_server.playlet_user 
		where
			user_id = ? 
	`

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()

	// playletChapter := models.PlayletUser{}
	// playletChapter.UserId = int64((*m)["userId"])
	// playletChapter.PlayletId = int64((*m)["playletId"].(float64))

	row := stmt.QueryRow((*m)["userId"])

	err = row.Scan(
		&playletUser.Id,
		&playletUser.UserId,
		&playletUser.PlayletUnlock,
	)
	if err != nil && err == sql.ErrNoRows {
		err = nil
	}

	// if cacheBytes, err := json.Marshal(books); err == nil {
	// 	log.Println("Save Books list to redis:", playletId)
	// 	r.redis.Set(ctx, cacheKey, cacheBytes, 24*time.Hour*36500).Result()
	// }

	return
}

func (r *PlayletRepository) SetUserPlayletChapter(ctx context.Context, m *map[string]interface{}, refreshCache bool) (err error) {

	var sqlString string
	if (*m)["playletHas"] == 0 {
		sqlString = `
		insert into playlet_server.playlet_user
			(
				playlet_unlock,
				user_id
			)
			values
			(
				?,
				?
			)
	`
	} else {
		sqlString = `
		update playlet_server.playlet_user
		set
			playlet_unlock = ?
		where
			user_id = ? 
		`
		//UPDATE `playlet_user` SET `playlet_unlock`='1,1,1,1,1,1' WHERE `playlet_user`.`user_id` = 1 AND `playlet_user`.`playlet_id` = 2
	}

	stmt, err := r.db.Prepare(sqlString)
	if err != nil {
		return
	}
	defer stmt.Close()
	// nowString := utilities.GetNowString()
	// stmt.SetLogger(log.New(os.Stdout, "SQL: ", log.Ltime))

	_, err = stmt.ExecContext(
		ctx,
		(*m)["playletUnlock"],
		(*m)["userId"],
	)
	return
}
