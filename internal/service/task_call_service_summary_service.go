package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"

	"gorm.io/gorm"
)

const (
	strTrue  = "true"
	strFalse = "false"
)

type TaskCallServiceSummaryService interface {
	SaveTaskCallServiceSummary(ctx context.Context, req dto.SaveTaskCallServiceSummaryReq, operator string) (*dto.TaskCallServiceSummaryDetailResp, error)
	GetLatestTaskCallServiceSummaryByMainID(ctx context.Context, mainID string) (*dto.TaskCallServiceSummaryDetailResp, error)
}

type taskCallServiceSummaryService struct {
	repo      dao.TaskCallServiceSummaryRepository
	fieldRepo dao.ServiceSummaryTemplateFieldRepository
	once      sync.Once
}

var (
	taskCallServiceSummaryServiceInstance TaskCallServiceSummaryService
	taskCallServiceSummaryServiceOnce     sync.Once
)

func GetTaskCallServiceSummaryService() TaskCallServiceSummaryService {
	taskCallServiceSummaryServiceOnce.Do(func() {
		taskCallServiceSummaryServiceInstance = &taskCallServiceSummaryService{}
	})
	return taskCallServiceSummaryServiceInstance
}

func (s *taskCallServiceSummaryService) getRepo() dao.TaskCallServiceSummaryRepository {
	s.once.Do(func() {
		s.repo = dao.NewTaskCallServiceSummaryRepository(database.GetDB())
		s.fieldRepo = dao.NewServiceSummaryTemplateFieldRepository(database.GetDB())
	})
	return s.repo
}

func (s *taskCallServiceSummaryService) SaveTaskCallServiceSummary(ctx context.Context, req dto.SaveTaskCallServiceSummaryReq, operator string) (*dto.TaskCallServiceSummaryDetailResp, error) {
	s.getRepo()
	mainID := strings.TrimSpace(req.MainID)
	templateID := strings.TrimSpace(req.TemplateID)
	if mainID == "" {
		return nil, errors.New("mainId 不能为空")
	}
	if templateID == "" {
		return nil, errors.New("templateId 不能为空")
	}

	now := time.Now()
	summaryID := generateShortSummaryID()
	row := &model.TaskCallServiceSummary{
		SummaryID:  summaryID,
		MainID:     mainID,
		TemplateID: templateID,
		SubmitTime: &now,
		SubmitBy:   operator,
		Remark:     strings.TrimSpace(req.Remark),
		CreatedBy:  operator,
		UpdatedBy:  operator,
	}
	values := make([]model.TaskCallServiceSummaryValue, 0, len(req.Values))
	for i, v := range req.Values {
		fieldID := strings.TrimSpace(v.FieldID)
		if fieldID == "" {
			continue
		}
		sortOrder := v.SortOrder
		if sortOrder <= 0 {
			sortOrder = i + 1
		}
		values = append(values, model.TaskCallServiceSummaryValue{
			SummaryID:  summaryID,
			MainID:     mainID,
			FieldID:    fieldID,
			FieldType:  strings.TrimSpace(v.FieldType),
			FieldValue: toFieldValueString(v.FieldValue),
			SortOrder:  sortOrder,
		})
	}
	if err := s.repo.CreateWithValues(ctx, row, values); err != nil {
		return nil, err
	}
	// 异步保单手机号绑定，不影响当前保存流程
	//GetTaskCallService().TryAsyncBindPolicyPhoneBySummary(req, operator)
	return s.buildDetailResp(ctx, row, values)
}

func (s *taskCallServiceSummaryService) GetLatestTaskCallServiceSummaryByMainID(ctx context.Context, mainID string) (*dto.TaskCallServiceSummaryDetailResp, error) {
	s.getRepo()
	mainID = strings.TrimSpace(mainID)
	if mainID == "" {
		return nil, errors.New("mainId 不能为空")
	}
	row, err := s.repo.FindLatestByMainID(ctx, mainID)
	if err != nil {
		return nil, err
	}
	values, err := s.repo.ListValuesBySummaryID(ctx, row.SummaryID)
	if err != nil {
		return nil, err
	}
	return s.buildDetailResp(ctx, row, values)
}

func (s *taskCallServiceSummaryService) buildDetailResp(ctx context.Context, row *model.TaskCallServiceSummary, values []model.TaskCallServiceSummaryValue) (*dto.TaskCallServiceSummaryDetailResp, error) {
	fieldNameMap, _ := s.loadFieldNameMap(ctx, values)
	resp := &dto.TaskCallServiceSummaryDetailResp{
		SummaryID:  row.SummaryID,
		MainID:     row.MainID,
		TemplateID: row.TemplateID,
		SubmitBy:   row.SubmitBy,
		Remark:     row.Remark,
		Values:     make([]dto.TaskCallServiceSummaryValueResp, 0, len(values)),
	}
	if row.SubmitTime != nil {
		resp.SubmitTime = row.SubmitTime.Format("2006-01-02 15:04:05")
	}
	for _, v := range values {
		resp.Values = append(resp.Values, dto.TaskCallServiceSummaryValueResp{
			FieldID:    v.FieldID,
			FieldName:  fieldNameMap[v.FieldID],
			FieldType:  v.FieldType,
			FieldValue: v.FieldValue,
			SortOrder:  v.SortOrder,
		})
	}
	return resp, nil
}

func (s *taskCallServiceSummaryService) loadFieldNameMap(ctx context.Context, values []model.TaskCallServiceSummaryValue) (map[string]string, error) {
	ids := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, v := range values {
		if v.FieldID == "" {
			continue
		}
		if _, ok := seen[v.FieldID]; ok {
			continue
		}
		seen[v.FieldID] = struct{}{}
		ids = append(ids, v.FieldID)
	}
	if len(ids) == 0 {
		return map[string]string{}, nil
	}
	rows, err := s.fieldRepo.FindByFieldIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(rows))
	for _, r := range rows {
		m[r.FieldID] = r.FieldName
	}
	return m, nil
}

func toFieldValueString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch vv := v.(type) {
	case string:
		return vv
	case []byte:
		return string(vv)
	case float64:
		return strconv.FormatFloat(vv, 'f', -1, 64)
	case bool:
		if vv {
			return strTrue
		}
		return strFalse
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

//nolint:mnd
func generateShortSummaryID() string {
	base := strings.ToUpper(strconv.FormatInt(time.Now().UnixNano(), 36))
	if len(base) > 10 {
		base = base[len(base)-10:]
	}
	return "S" + base
}

func IsSummaryNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
