package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"fmt"
	"sync"
)

type PublicOpinionArticleService interface {
	Receive(ctx context.Context, req dto.PublicOpinionArticleReceiveRequest, rawBody string) error
}

type publicOpinionArticleService struct {
	repo dao.PublicOpinionArticleRepository
	once sync.Once
}

var (
	publicOpinionArticleServiceInstance PublicOpinionArticleService
	publicOpinionArticleServiceOnce     sync.Once
)

func GetPublicOpinionArticleService() PublicOpinionArticleService {
	publicOpinionArticleServiceOnce.Do(func() {
		publicOpinionArticleServiceInstance = &publicOpinionArticleService{}
	})
	return publicOpinionArticleServiceInstance
}

func (s *publicOpinionArticleService) initRepos() {
	s.once.Do(func() {
		s.repo = dao.NewPublicOpinionArticleRepository(database.GetDB())
	})
}

func (s *publicOpinionArticleService) Receive(ctx context.Context, req dto.PublicOpinionArticleReceiveRequest, rawBody string) error {
	s.initRepos()

	article := &model.PublicOpinionArticle{
		MD5DocID:         req.MD5DocID,
		Headline:         req.Headline,
		Content:          req.Content,
		PubTime:          req.PubTime,
		AlertSummary:     req.AlertSummary,
		Source:           req.Source,
		Author:           req.Author,
		DocURL:           req.DocURL,
		ProfileURL:       req.ProfileURL,
		SubjectSentiment: req.SubjectSentiment,
		Keyword:          req.Keyword,
		IsOCR:            req.IsOCR,
		OCRContent:       req.OCRContent,
		Region:           req.Region,
		PushTime:         req.PushTime,
		FansCnt:          req.FansCnt,
		LikeCnt:          req.LikeCnt,
		ReplyCnt:         req.ReplyCnt,
		ForwardCnt:       req.ForwardCnt,
		ShareCnt:         req.ShareCnt,
		CollectCnt:       req.CollectCnt,
		ViewCnt:          req.ViewCnt,
		DataSource:       req.DataSource,
		RawBody:          &rawBody,
	}

	if err := s.repo.Create(ctx, article); err != nil {
		return fmt.Errorf("保存舆情文章数据失败: %w", err)
	}
	return nil
}
