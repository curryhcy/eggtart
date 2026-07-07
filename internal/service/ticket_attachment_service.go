package service

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"sync"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	cos "eggtart-backend/pkg/oss"
	"eggtart-backend/pkg/utils"
)

const (
	// MaxTicketAttachmentSize 单个工单附件大小上限：20MB
	MaxTicketAttachmentSize int64 = 20 * 1024 * 1024
	// MaxTicketAttachmentCount 单个工单下有效附件数量上限
	MaxTicketAttachmentCount int64 = 10
)

// TicketAttachmentService 工单附件服务接口
type TicketAttachmentService interface {
	Upload(ctx context.Context, fileBytes []byte, header *multipart.FileHeader, fileName string, ticketID, operatorID uint64) (*dto.TicketAttachmentItem, error)
	BatchUpload(ctx context.Context, fileBytesList [][]byte, headers []*multipart.FileHeader, fileNames []string, ticketID, operatorID uint64) (*dto.BatchUploadTicketAttachmentResp, error)
	Delete(ctx context.Context, req dto.DeleteTicketAttachmentReq) error
	List(ctx context.Context, req dto.TicketAttachmentListReq) (*dto.TicketAttachmentListResp, error)
}

// ticketAttachmentService 工单附件服务实现
type ticketAttachmentService struct {
	attachmentRepo dao.TicketAttachmentRepository
	ticketRepo     dao.TicketRepository
	once           sync.Once
}

var (
	ticketAttachmentServiceInstance TicketAttachmentService
	ticketAttachmentServiceOnce     sync.Once
)

// GetTicketAttachmentService 获取工单附件服务实例
func GetTicketAttachmentService() TicketAttachmentService {
	ticketAttachmentServiceOnce.Do(func() {
		ticketAttachmentServiceInstance = &ticketAttachmentService{}
	})
	return ticketAttachmentServiceInstance
}

func (s *ticketAttachmentService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.attachmentRepo = dao.NewTicketAttachmentRepository(db)
		s.ticketRepo = dao.NewTicketRepository(db)
	})
}

// transitionTicketToProcessing 将待分配/待处理工单流转为处理中，并记录操作日志
func (s *ticketAttachmentService) transitionTicketToProcessing(ctx context.Context, ticket *model.Ticket, operatorID uint64) error {
	if ticket.Status != model.TicketStatusPendingAssign && ticket.Status != model.TicketStatusPending {
		return nil
	}
	ctx = gormplugin.WithBeforeData(ctx, *ticket)
	ticket.Status = model.TicketStatusProcessing
	ticket.UpdatedBy = uint(operatorID)
	return s.ticketRepo.Update(ctx, ticket)
}

// Upload 上传文件到 COS 并创建工单附件记录
func (s *ticketAttachmentService) Upload(ctx context.Context, fileBytes []byte, header *multipart.FileHeader, fileName string, ticketID, operatorID uint64) (*dto.TicketAttachmentItem, error) {
	s.initRepos()

	// 检查工单是否存在
	ticket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		return nil, errors.New("工单不存在")
	}
	if ticket.Status == model.TicketStatusSuspended || ticket.Status == model.TicketStatusClosed {
		return nil, errors.New("工单已挂起或已关闭，不能上传附件")
	}

	fileSize := int64(len(fileBytes))

	count, err := s.attachmentRepo.CountByTicketID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if count >= MaxTicketAttachmentCount {
		return nil, errors.New("单个工单下有效附件不能超过10个")
	}

	client := cos.GetClient()
	if client == nil {
		return nil, errors.New("COS客户端未初始化")
	}

	fileURL, _, _, _, err := client.UploadFileWithContentType(ctx, fileBytes, header, fileName, "ticket_attachment", ticketID)
	if err != nil {
		logger.Errorf(nil, "上传文件到COS失败: %v", err)
		return nil, errors.New("上传文件失败")
	}

	attachment := &model.TicketAttachment{
		TicketID:   ticketID,
		FileName:   fileName,
		FileURL:    fileURL,
		FileURLMD5: utils.MD5String(fileURL),
		FileSize:   fileSize,
		CreatedBy:  operatorID,
	}

	if err := s.attachmentRepo.Create(ctx, attachment); err != nil {
		return nil, err
	}

	if err := s.transitionTicketToProcessing(ctx, ticket, operatorID); err != nil {
		logger.ErrorfCtxf(ctx, "上传附件后更新工单状态失败: ticket_id=%d err=%v", ticketID, err)
		return nil, errors.New("上传附件成功，但更新工单状态失败")
	}

	return &dto.TicketAttachmentItem{
		AttachmentID: attachment.ID,
		TicketID:     attachment.TicketID,
		FileName:     attachment.FileName,
		FileURL:      attachment.FileURL,
		FileURLMD5:   attachment.FileURLMD5,
		FileSize:     attachment.FileSize,
		CreatedBy:    attachment.CreatedBy,
		CreatedAt:    dto.FormatTime(&attachment.CreatedAt),
	}, nil
}

// BatchUpload 批量上传文件到 COS 并创建工单附件记录
func (s *ticketAttachmentService) BatchUpload(ctx context.Context, fileBytesList [][]byte, headers []*multipart.FileHeader, fileNames []string, ticketID, operatorID uint64) (*dto.BatchUploadTicketAttachmentResp, error) {
	s.initRepos()

	// 检查工单是否存在
	ticket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		return nil, errors.New("工单不存在")
	}
	if ticket.Status == model.TicketStatusSuspended || ticket.Status == model.TicketStatusClosed {
		return nil, errors.New("工单已挂起或已关闭，不能上传附件")
	}

	n := len(fileBytesList)
	if n == 0 {
		return nil, errors.New("请上传文件")
	}
	if n != len(headers) || n != len(fileNames) {
		return nil, errors.New("文件、文件名数量不一致")
	}

	for i, fileBytes := range fileBytesList {
		if int64(len(fileBytes)) > MaxTicketAttachmentSize {
			return nil, fmt.Errorf("第 %d 个文件大小不能超过20MB", i+1)
		}
	}

	count, err := s.attachmentRepo.CountByTicketID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if count+int64(n) > MaxTicketAttachmentCount {
		return nil, errors.New("单个工单下有效附件不能超过10个")
	}

	client := cos.GetClient()
	if client == nil {
		return nil, errors.New("COS客户端未初始化")
	}

	attachments := make([]*model.TicketAttachment, 0, n)
	for i, fileBytes := range fileBytesList {
		fileURL, _, _, _, err := client.UploadFileWithContentType(ctx, fileBytes, headers[i], fileNames[i], "ticket_attachment", ticketID)
		if err != nil {
			logger.Errorf(nil, "第 %d 个文件上传到COS失败: %v", i+1, err)
			return nil, fmt.Errorf("第 %d 个文件上传失败", i+1)
		}

		attachments = append(attachments, &model.TicketAttachment{
			TicketID:   ticketID,
			FileName:   fileNames[i],
			FileURL:    fileURL,
			FileURLMD5: utils.MD5String(fileURL),
			FileSize:   int64(len(fileBytes)),
			CreatedBy:  operatorID,
		})
	}

	if err := s.attachmentRepo.BatchCreate(ctx, attachments); err != nil {
		return nil, err
	}

	if err := s.transitionTicketToProcessing(ctx, ticket, operatorID); err != nil {
		logger.Errorf(nil, "批量上传附件后更新工单状态失败: ticket_id=%d err=%v", ticketID, err)
		return nil, errors.New("上传附件成功，但更新工单状态失败")
	}

	list := make([]dto.TicketAttachmentItem, 0, len(attachments))
	for _, attachment := range attachments {
		list = append(list, dto.TicketAttachmentItem{
			AttachmentID: attachment.ID,
			TicketID:     attachment.TicketID,
			FileName:     attachment.FileName,
			FileURL:      attachment.FileURL,
			FileURLMD5:   attachment.FileURLMD5,
			FileSize:     attachment.FileSize,
			CreatedBy:    attachment.CreatedBy,
			CreatedAt:    dto.FormatTime(&attachment.CreatedAt),
		})
	}

	return &dto.BatchUploadTicketAttachmentResp{List: list}, nil
}

// Delete 删除工单附件
func (s *ticketAttachmentService) Delete(ctx context.Context, req dto.DeleteTicketAttachmentReq) error {
	s.initRepos()

	// 先查询附件用于记录操作日志
	attachment, err := s.attachmentRepo.FindByID(ctx, req.AttachmentID)
	if err != nil {
		return errors.New("工单附件不存在")
	}

	// 检查工单状态，挂起/关闭工单禁止删除附件
	ticket, err := s.ticketRepo.FindByID(ctx, attachment.TicketID)
	if err != nil {
		return errors.New("工单不存在")
	}
	if ticket.Status == model.TicketStatusSuspended || ticket.Status == model.TicketStatusClosed {
		return errors.New("工单已挂起或已关闭，不能删除附件")
	}

	// 将删除前数据存入 context，供 GORM 钩子使用
	ctx = gormplugin.WithBeforeData(ctx, attachment)

	return s.attachmentRepo.SoftDeleteByID(ctx, req.AttachmentID)
}

// List 查询工单附件列表
func (s *ticketAttachmentService) List(ctx context.Context, req dto.TicketAttachmentListReq) (*dto.TicketAttachmentListResp, error) {
	s.initRepos()

	// 检查工单是否存在
	if _, err := s.ticketRepo.FindByID(ctx, req.TicketID); err != nil {
		return nil, errors.New("工单不存在")
	}

	attachments, err := s.attachmentRepo.FindByTicketID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	list := make([]dto.TicketAttachmentItem, 0, len(attachments))
	for _, attachment := range attachments {
		list = append(list, dto.TicketAttachmentItem{
			AttachmentID: attachment.ID,
			TicketID:     attachment.TicketID,
			FileName:     attachment.FileName,
			FileURL:      attachment.FileURL,
			FileURLMD5:   attachment.FileURLMD5,
			FileSize:     attachment.FileSize,
			CreatedBy:    attachment.CreatedBy,
			CreatedAt:    dto.FormatTime(&attachment.CreatedAt),
		})
	}

	return &dto.TicketAttachmentListResp{List: list}, nil
}
