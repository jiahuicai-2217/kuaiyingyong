package playlet

import (
	"context"
	"mh_playlet_server/core/playlet/models"
	"mh_playlet_server/core/playlet/repositories"

	"codeup.aliyun.com/5f197749db0493ecef90a948/Maplehaze-Base/golang_common/databases/holoclient"
)

type SaveDataService struct {
	repository *repositories.SaveDataRepository
}

func NewSaveDataService(postgres *holoclient.HoloClient) *SaveDataService {
	repository := repositories.NewSaveDataRepository(postgres)
	return &SaveDataService{repository}
}

func (s *SaveDataService) Req(ctx context.Context, req models.Req) (err error) {
	err = s.repository.Req(ctx, req, false)
	return
}
func (s *SaveDataService) Clk(ctx context.Context, clk models.Clk) (err error) {
	err = s.repository.Clk(ctx, clk, false)
	return
}

func (s *SaveDataService) Win(ctx context.Context, win models.Win) (err error) {
	err = s.repository.Win(ctx, win, false)
	return
}

func (s *SaveDataService) Exp(ctx context.Context, exp models.Exp) (err error) {
	err = s.repository.Exp(ctx, exp, false)
	return
}
