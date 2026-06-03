package playlet

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/playlet/repositories"
	"mh_playlet_server/core/utils/array"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

type PlayletService struct {
	repository *repositories.PlayletRepository
	// providers  []interfaces.ProviderServiceInterface
}

func NewPlayletService(db *sql.DB, redis *redis.Client) *PlayletService {
	repository := repositories.NewPlayletRepository(db, redis)
	return &PlayletService{repository}
}

func (s *PlayletService) PlayletDetail(ctx context.Context) (playlets []models.Playlet, err error) {
	playlets, err = s.repository.PlayletDetail(ctx, false)
	return
}
func (s *PlayletService) PlayletChapterDetail(ctx context.Context, m *map[string]interface{}) (playletChapters []models.PlayletChapter, err error) {
	playletChapters, err = s.repository.PlayletChapterDetail(ctx, m, true)
	if err != nil || (*m)["userId"] == -1 {
		return
	}
	var playletUser models.PlayletUser
	playletUser, err = s.repository.GetUserPlayletChapter(ctx, m, true)
	if err != nil || playletUser.PlayletUnlock == "" {
		return
	}
	var nowMap map[int64]string
	err = json.Unmarshal([]byte(playletUser.PlayletUnlock), &nowMap)
	if err != nil {
		log.Println("Error parsing JSON:", err)
		return
	}
	playletIdInt := int64((*m)["playletId"].(float64))
	playletUser.PlayletUnlock = nowMap[playletIdInt]
	if err != nil {
		return
	}
	unlockArray := strings.Split(playletUser.PlayletUnlock, ",")

	for index := range playletChapters {
		if array.IndexOfString(unlockArray, playletChapters[index].PlayletChapterNumber) != -1 {
			playletChapters[index].PlayletLock = "0"
		}
	}
	return
}

func (s *PlayletService) GetUserPlayletChapter(ctx context.Context, m *map[string]interface{}) (playletUser models.PlayletUser, err error) {
	playletUser, err = s.repository.GetUserPlayletChapter(ctx, m, true)
	return
}

func (s *PlayletService) SetUserPlayletChapter(ctx context.Context, m *map[string]interface{}) (err error) {

	var playletUser models.PlayletUser
	playletUser, err = s.repository.GetUserPlayletChapter(ctx, m, true)
	if err != nil {
		return
	}
	var playletChapterLastDetail models.PlayletChapter
	if int((*m)["playletId"].(float64)) == 0 {
		return
	}
	playletChapterLastDetail, err = s.repository.PlayletChapterLastDetail(ctx, m, true)

	if err != nil {
		return
	}

	var builder strings.Builder
	var nowMap map[int64]string
	(*m)["playletHas"] = 0
	playletNum := int((*m)["playletNum"].(float64))
	playletUnlock := int((*m)["playletUnlock"].(float64))
	playletIdInt := int64((*m)["playletId"].(float64))

	if playletUser.PlayletUnlock != "" {
		err = json.Unmarshal([]byte(playletUser.PlayletUnlock), &nowMap)

		if err != nil {
			log.Println("Error parsing JSON:", err)
			return
		}
		playletUnlockOneStr := nowMap[playletIdInt]
		if playletUnlockOneStr != "" {
			builder.WriteString(playletUnlockOneStr)
			unlockArray := strings.Split(playletUnlockOneStr, ",")
			playletChapterNumberStr := playletChapterLastDetail.PlayletChapterNumber
			playletChapterNumber, errAtoi := strconv.Atoi(playletChapterNumberStr)

			if errAtoi != nil {
				return errAtoi
			}
			for i := 0; i < playletNum; i++ {
				newNum := i + playletUnlock
				if playletChapterNumber < newNum {
					break
				}
				new := strconv.Itoa(newNum)

				if array.IndexOfString(unlockArray, new) != -1 {
					playletNum++
				} else {
					builder.WriteString(",")
					builder.WriteString(new)
				}
			}
		} else {
			for i := 0; i < playletNum; i++ {
				new := strconv.Itoa(i + playletUnlock)

				if i != 0 {
					builder.WriteString(",")
				}
				builder.WriteString(new)
			}
		}
		nowMap[playletIdInt] = builder.String()
		(*m)["playletHas"] = 1
	} else {
		for i := 0; i < playletNum; i++ {
			new := strconv.Itoa(i + playletUnlock)
			if i != 0 {
				builder.WriteString(",")
			}
			builder.WriteString(new)
		}
		nowMap = map[int64]string{
			playletIdInt: builder.String(),
		}
	}

	var jsonStr []byte
	jsonStr, err = json.Marshal(nowMap)
	if err != nil {
		log.Println("Error converting map to JSON:", err)
		return
	}
	(*m)["playletUnlock"] = string(jsonStr)

	err = s.repository.SetUserPlayletChapter(ctx, m, true)
	return
}
