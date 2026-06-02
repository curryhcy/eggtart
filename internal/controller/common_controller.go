package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/facecheck"
	"eggtart-backend/pkg/logger"
	cos "eggtart-backend/pkg/oss"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/skip2/go-qrcode"
	"gorm.io/gorm"
)

const (
	faceVerifyRedisKeyPrefix = "face_verify:ok:"
	faceVerifyTTL            = 5 * time.Minute

	qrCodeURLPrefix      = "https://eggtart.tianjinzhaofa.cn/h5/capture"
	qrCodeRedisKeyPrefix = "face_verify:qrcode:"
	qrCodeRedisKeyTTL    = 3 * time.Minute

	qrCodeScannedKeyPrefix = "face_verify:qrcode_scanned:"
	qrCodeScannedKeyTTL    = 3 * time.Minute

	faceVerifyEncUsernameCtxKey = "face_verify_enc_username"
	faceVerifyChannelCtxKey     = "face_verify_channel"
	faceVerifyEmailCtxKey       = "face_verify_email"
	faceVerifyChannelNaicha     = "naicha"
)

// CommonController 通用接口控制器
type CommonController struct {
}

// NewCommonController 创建通用接口控制器
func NewCommonController() *CommonController {
	return &CommonController{}
}

// UploadFile 通用文件上传接口
// 表单参数:
//   - file: 文件 (required)
//   - fileType: 文件类型 (optional)，可选值：image-图片, audio-音频, video-视频, document-文档, other-其他，默认other
//   - bizId: 业务ID (optional)，用于生成文件路径
//   - bizType: 业务类型 (optional)，如 ticket, record, user 等，默认default
func (c *CommonController) UploadFile(ctx *gin.Context) {
	// 获取上传的文件
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请上传文件"))
		return
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			logger.Errorf(nil, "关闭上传文件失败: %v", closeErr)
		}
	}()

	// 获取文件类型
	fileType := ctx.PostForm("fileType")
	if fileType == "" {
		fileType = "other"
	}

	// 获取业务ID（可选）
	var bizID uint64
	bizIDStr := ctx.PostForm("bizId")
	if bizIDStr != "" {
		bizID, _ = strconv.ParseUint(bizIDStr, 10, 64)
	}

	// 获取业务类型（可选）
	bizType := ctx.PostForm("bizType")
	if bizType == "" {
		bizType = "default"
	}

	// 检查文件类型
	//contentType := header.Header.Get("Content-Type")
	//if !isAllowedFileType(contentType, fileType) {
	//	ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "不支持的文件类型"))
	//	return
	//}

	// 检查文件大小 (最大100MB)
	const maxFileSize = 100 * 1024 * 1024
	if header.Size > maxFileSize {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "文件大小不能超过100MB"))
		return
	}

	// 读取文件内容，检测 AMR 格式并转换为 MP3
	fileBytes, err := io.ReadAll(io.LimitReader(file, maxFileSize))
	if err != nil {
		logger.Errorf(nil, "读取上传文件失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "读取文件失败"))
		return
	}

	// 上传到COS
	client := cos.GetClient()
	if client == nil {
		logger.Errorf(nil, "COS客户端未初始化")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "文件上传服务暂不可用"))
		return
	}

	reqCtx := ctx.Request.Context()
	fileURL, fileName, fileSize, err := c.uploadFile(reqCtx, client, fileBytes, header, fileType, bizType, bizID)
	if err != nil {
		logger.Errorf(nil, "上传文件失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "上传文件失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.UploadFileResp{
		FileURL:  fileURL,
		FileName: fileName,
		FileType: fileType,
		FileSize: fileSize,
	}))
}

// uploadFile 上传文件，如果是 AMR 格式则自动转换为 MP3
func (c *CommonController) uploadFile(
	reqCtx context.Context,
	client *cos.Client,
	fileBytes []byte,
	header *multipart.FileHeader,
	fileType, bizType string,
	bizID uint64,
) (string, string, int64, error) {
	// 检测浏览器不支持的音频格式并转换为 MP3
	if utils.NeedsAudioConversion(header.Filename) {
		mp3Bytes, convErr := utils.ConvertAudioToMp3(fileBytes)
		if convErr == nil && len(mp3Bytes) > 0 {
			fileBytes = mp3Bytes
			// 替换文件扩展名为 .mp3
			oldName := header.Filename
			ext := filepath.Ext(oldName)
			newName := oldName[:len(oldName)-len(ext)] + ".mp3"
			header.Filename = newName
			logger.InfofCtxf(reqCtx, "音频文件已转换为MP3: %s -> %s (原%d字节, 转换后%d字节)", oldName, newName, len(fileBytes), len(mp3Bytes))
		} else {
			logger.ErrorfCtxf(reqCtx, "音频转MP3失败: %v", convErr)
		}
	}

	fileURL, fileName, err := client.UploadFileFromBytes(reqCtx, fileBytes, header, fileType, bizType, bizID)
	if err != nil {
		return "", "", 0, err
	}

	return fileURL, fileName, int64(len(fileBytes)), nil
}

// EraseUserFacePhoto 管理员抹除指定用户的人脸底图
// 鉴权：仅 username=admin 可操作
// 请求体 JSON：{"username":"目标登录名"}
func (c *CommonController) EraseUserFacePhoto(ctx *gin.Context) {
	var body struct {
		Username string `json:"username" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求体须为 JSON 且包含 username"))
		return
	}
	targetUsername := strings.TrimSpace(body.Username)
	if targetUsername == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "username 不能为空"))
		return
	}

	reqCtx := ctx.Request.Context()
	userRepo := dao.NewUserRepository(database.GetDB())
	user, err := userRepo.FindByUsername(reqCtx, targetUsername)
	if err != nil || user == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户不存在"))
		return
	}

	user.UserPhoto = ""
	if err := userRepo.Update(reqCtx, user); err != nil {
		logger.Errorf(ctx, "erase user face photo failed: username=%s err=%v", targetUsername, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "抹除失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{
		"username": targetUsername,
		"erased":   true,
	}))
}

// QRCode 生成二维码（返回 image/png）
// GET /api/v1/qrcode?username=xxx
func (c *CommonController) QRCode(ctx *gin.Context) {
	username := ctx.Query("username")
	if username == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "username 不能为空"))
		return
	}

	enc, err := utils.EncodeEncryptedUsername(username)
	if err != nil {
		logger.Errorf(ctx, "encode username failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "username 非法"))
		return
	}

	rdb := database.GetRedis()
	if rdb == nil {
		logger.Errorf(ctx, "redis not initialized")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return
	}
	if err := rdb.Set(ctx, qrCodeRedisKeyPrefix+enc, "1", qrCodeRedisKeyTTL).Err(); err != nil {
		logger.Errorf(ctx, "set qrcode redis key failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return
	}

	qrContent := qrCodeURLPrefix + "?encrypted_username=" + url.QueryEscape(enc)
	png, err := qrcode.Encode(qrContent, qrcode.Medium, 256) //nolint:mnd
	if err != nil {
		logger.Errorf(ctx, "generate qrcode failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "生成二维码失败"))
		return
	}

	ctx.Data(http.StatusOK, "image/png", png)
}

// QRCodeScanStatus 轮询接口：判断二维码是否已被扫描（由 FaceVerify 消费并打标）。
// 参数：
// - username: 二维码里的加密用户名（URL query 里的 username=...）
// - encrypted_username: 兼容参数名（可选）
// 返回：
// - is_scanned: bool
func (c *CommonController) QRCodeScanStatus(ctx *gin.Context) {
	enc := strings.TrimSpace(ctx.Query("username"))
	if enc == "" {
		enc = normalizeEncryptedUsername(strings.TrimSpace(ctx.Query("encrypted_username")))
	} else {
		enc, _ = utils.EncodeEncryptedUsername(enc)
	}
	if enc == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "username 不能为空"))
		return
	}

	rdb := database.GetRedis()
	if rdb == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务暂不可用"))
		return
	}

	_, err := rdb.Get(ctx, qrCodeScannedKeyPrefix+enc).Result()
	if err != nil {
		if err == redis.Nil {
			ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{"is_scanned": false}))
			return
		}
		logger.Errorf(ctx, "qrcode scan status get failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return
	}

	if err := rdb.Del(ctx, qrCodeScannedKeyPrefix+enc).Err(); err != nil {
		logger.Errorf(ctx, "qrcode scan status del failed: %v", err)
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{"is_scanned": true}))
}

// FaceVerify 个人脸比对/录入接口
// multipart/form-data 参数：
// - user_photo: 用户相片（图片流）
// - encrypted_username: 加密后的用户名（支持 base64/base64url；解码失败会回退为原字符串）
//
// 逻辑：
// 1) 解密用户名 -> 查用户
// 2) 如果用户有 user_photo：下载相片，与当前图片调用远端比对服务
// 3) 如果没有 user_photo：上传当前图片到 COS，并写入 users.user_photo
func (c *CommonController) FaceVerify(ctx *gin.Context) {
	const maxUploadBytes = 10 * 1024 * 1024

	start := time.Now()
	username, ok := parseEncryptedUsernameOrRespond(ctx)
	if !ok {
		return
	}

	fileHeader, uploadedBytes, ok := readUserPhotoOrRespond(ctx, maxUploadBytes)
	if !ok {
		logger.Infof(ctx, "face_verify rejected: username=%s reason=invalid_upload cost_ms=%d", username, time.Since(start).Milliseconds())
		return
	}

	reqCtx := ctx.Request.Context()
	userRepo := dao.NewUserRepository(database.GetDB())
	user, err := userRepo.FindByUsername(reqCtx, username)
	if err != nil || user == nil {
		logger.Infof(ctx, "face_verify rejected: username=%s reason=user_not_found cost_ms=%d", username, time.Since(start).Milliseconds())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户不存在"))
		return
	}

	c.runFaceVerifyForUser(ctx, start, userRepo, user, fileHeader, uploadedBytes)
}

// FaceVerifyByEmail 通过邮箱进行人脸比对/录入
// multipart/form-data 参数：
// - channel: 渠道标识
// - email: 用户邮箱
// - user_photo: 用户相片（图片流）
//
// 逻辑：先通过邮箱查用户，再走与 FaceVerify 相同的录入/比对流程
func (c *CommonController) FaceVerifyByEmail(ctx *gin.Context) {
	const maxUploadBytes = 10 * 1024 * 1024

	start := time.Now()
	channel := strings.TrimSpace(ctx.PostForm("channel"))
	if channel == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "channel 不能为空"))
		return
	}
	email := strings.TrimSpace(ctx.PostForm("email"))
	if email == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "email 不能为空"))
		return
	}

	fileHeader, uploadedBytes, ok := readUserPhotoOrRespond(ctx, maxUploadBytes)
	if !ok {
		logger.Infof(ctx, "face_verify_by_email rejected: channel=%s email=%s reason=invalid_upload cost_ms=%d", channel, email, time.Since(start).Milliseconds())
		return
	}

	reqCtx := ctx.Request.Context()
	userRepo := dao.NewUserRepository(database.GetDB())
	user, err := userRepo.FindByEmail(reqCtx, email)
	if err != nil || user == nil {
		logger.Infof(ctx, "face_verify_by_email rejected: channel=%s email=%s reason=user_not_found cost_ms=%d", channel, email, time.Since(start).Milliseconds())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户不存在"))
		return
	}

	logger.Infof(ctx, "face_verify_by_email start: channel=%s email=%s username=%s user_id=%d", channel, email, user.Username, user.ID)
	ctx.Set(faceVerifyChannelCtxKey, channel)
	ctx.Set(faceVerifyEmailCtxKey, email)
	c.runFaceVerifyForUser(ctx, start, userRepo, user, fileHeader, uploadedBytes)
}

// CheckEmailExists 校验邮箱是否已注册
// GET 参数：email（query）
func (c *CommonController) CheckEmailExists(ctx *gin.Context) {
	email := strings.TrimSpace(ctx.Query("email"))
	if email == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "email 不能为空"))
		return
	}

	userRepo := dao.NewUserRepository(database.GetDB())
	user, err := userRepo.FindByEmail(ctx.Request.Context(), email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{
				"email":  email,
				"exists": false,
			}))
			return
		}
		logger.Errorf(ctx, "check email exists failed: email=%s err=%v", email, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{
		"email":  email,
		"exists": user != nil,
	}))
}

func (c *CommonController) runFaceVerifyForUser(
	ctx *gin.Context,
	start time.Time,
	userRepo dao.UserRepository,
	user *model.User,
	fileHeader *multipart.FileHeader,
	uploadedBytes []byte,
) {
	reqCtx := ctx.Request.Context()
	username := user.Username
	if strings.TrimSpace(user.UserPhoto) == "" {
		c.faceVerifyEnroll(ctx, reqCtx, start, username, userRepo, user, fileHeader, uploadedBytes)
		return
	}
	c.faceVerifyCompare(ctx, start, reqCtx, username, user, uploadedBytes, strings.TrimSpace(user.UserPhoto))
}

func (c *CommonController) faceVerifyEnroll(
	ctx *gin.Context,
	reqCtx context.Context,
	start time.Time,
	username string,
	userRepo dao.UserRepository,
	user *model.User,
	fileHeader *multipart.FileHeader,
	uploadedBytes []byte,
) {
	if !validateUploadedPhotoHasFace(reqCtx, ctx, uploadedBytes) {
		logger.Infof(ctx, "face_verify rejected: username=%s user_id=%d reason=no_face cost_ms=%d", username, user.ID, time.Since(start).Milliseconds())
		return
	}

	fileURL, ok := enrollUserPhotoOrRespond(reqCtx, ctx, userRepo, user, fileHeader)
	if !ok {
		logger.Infof(ctx, "face_verify failed: username=%s user_id=%d reason=enroll_failed cost_ms=%d", username, user.ID, time.Since(start).Milliseconds())
		return
	}

	logger.Infof(ctx, "face_verify enroll ok: username=%s user_id=%d cost_ms=%d", username, user.ID, time.Since(start).Milliseconds())
	markQRCodeScannedIfPresent(reqCtx, ctx)
	if err := setFaceVerifyOK(reqCtx, username); err != nil {
		logger.Errorf(ctx, "face_verify set redis key failed: username=%s user_id=%d err=%v", username, user.ID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return
	}
	notifyNaichaFaceVerifyPassIfNeeded(reqCtx, ctx)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{
		"mode":       "enroll",
		"username":   username,
		"user_photo": fileURL,
		"is_check":   true,
	}))
}

func (c *CommonController) faceVerifyCompare(
	ctx *gin.Context,
	start time.Time,
	reqCtx context.Context,
	username string,
	user *model.User,
	uploadedBytes []byte,
	userPhoto string,
) {
	uid := user.ID
	remote, err := facecheck.CompareBytesWithURL(reqCtx, uploadedBytes, userPhoto)
	if err != nil {
		logger.Errorf(ctx, "face_verify compare failed: username=%s user_id=%d err=%v cost_ms=%d", username, uid, err, time.Since(start).Milliseconds())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "人脸比对失败"))
		return
	}
	if remote == nil || !remote.OK {
		logger.Infof(ctx, "face_verify compare not ok: username=%s user_id=%d remote_nil=%v ok=%v cost_ms=%d", username, uid, remote == nil, safeOK(remote), time.Since(start).Milliseconds())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "人脸比对未完成"))
		return
	}
	if !remote.IsPersonOne {
		logger.Infof(ctx, "face_verify mismatch: username=%s user_id=%d score=%.2f dist=%.4f cost_ms=%d", username, uid, safeScore(remote), safeDistance(remote), time.Since(start).Milliseconds())
		ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{
			"ok":               remote.OK,
			"mode":             "compare",
			"is_check":         false,
			"username":         username,
			"user_photo":       userPhoto,
			"is_person_one":    false,
			"score":            safeScore(remote),
			"distance":         safeDistance(remote),
			"distance_squared": safeDistanceSquared(remote),
			"num_faces_1":      safeNumFaces1(remote),
			"num_faces_2":      safeNumFaces2(remote),
			"backend":          safeBackend(remote),
		}))
		return
	}

	logger.Infof(ctx, "face_verify compare ok: username=%s user_id=%d score=%.2f dist=%.4f cost_ms=%d", username, uid, remote.Score, remote.Distance, time.Since(start).Milliseconds())
	markQRCodeScannedIfPresent(reqCtx, ctx)
	if err := setFaceVerifyOK(reqCtx, username); err != nil {
		logger.Errorf(ctx, "face_verify set redis key failed: username=%s user_id=%d err=%v", username, uid, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return
	}
	notifyNaichaFaceVerifyPassIfNeeded(reqCtx, ctx)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]any{
		"ok":               remote.OK,
		"mode":             "compare",
		"is_check":         true,
		"username":         username,
		"user_photo":       userPhoto,
		"is_person_one":    remote.IsPersonOne,
		"score":            remote.Score,
		"distance":         remote.Distance,
		"distance_squared": remote.DistanceSquared,
		"num_faces_1":      remote.NumFaces1,
		"num_faces_2":      remote.NumFaces2,
		"backend":          remote.Backend,
	}))
}

func setFaceVerifyOK(ctx context.Context, username string) error {
	rdb := database.GetRedis()
	if rdb == nil {
		logger.Errorf(nil, "redis not initialized, skip face_verify key set: username=%s", username)
		return fmt.Errorf("redis not initialized")
	}
	key := faceVerifyRedisKeyPrefix + username
	if err := rdb.Set(ctx, key, "1", faceVerifyTTL).Err(); err != nil {
		logger.Errorf(nil, "set face_verify key failed: username=%s err=%v", username, err)
		return err
	}
	return nil
}

func notifyNaichaFaceVerifyPassIfNeeded(reqCtx context.Context, ginCtx *gin.Context) {
	rawChannel, exists := ginCtx.Get(faceVerifyChannelCtxKey)
	if !exists {
		return
	}
	channel, ok := rawChannel.(string)
	if !ok || channel != faceVerifyChannelNaicha {
		return
	}
	rawEmail, exists := ginCtx.Get(faceVerifyEmailCtxKey)
	if !exists {
		return
	}
	email, ok := rawEmail.(string)
	if !ok || strings.TrimSpace(email) == "" {
		return
	}

	client := milkteaapi.NewClient("", nil)
	if _, err := client.MarkFaceVerifyPass(reqCtx, milkteaapi.MarkFaceVerifyPassRequest{Email: email}); err != nil {
		logger.Errorf(ginCtx, "naicha mark_face_verify_pass failed: email=%s err=%v", email, err)
		return
	}
	logger.Infof(ginCtx, "naicha mark_face_verify_pass ok: email=%s", email)
}

func parseEncryptedUsernameOrRespond(ctx *gin.Context) (string, bool) {
	// 优先：如果直接传了 username，就直接使用，不走解密/二维码校验
	plainUsername := strings.TrimSpace(ctx.PostForm("username"))
	if plainUsername != "" {
		return plainUsername, true
	}

	encUsername := normalizeEncryptedUsername(strings.TrimSpace(ctx.PostForm("encrypted_username")))
	if encUsername == "" {
		logger.Infof(ctx, "face_verify rejected: reason=missing_username_and_encrypted_username")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "username/encrypted_username 不能为空"))
		return "", false
	}

	// 必须来自二维码：校验一次性 key，并删除
	rdb := database.GetRedis()
	if rdb == nil {
		logger.Errorf(ctx, "redis not initialized")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return "", false
	}
	if _, err := getDelQRCodeKeyCompatible(ctx, rdb, qrCodeRedisKeyPrefix+encUsername); err != nil {
		if err == redis.Nil {
			logger.Infof(ctx, "face_verify rejected: reason=qrcode_key_missing")
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "二维码已失效"))
			return "", false
		}
		logger.Errorf(ctx, "face_verify rejected: redis getdel qrcode key failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "redis服务告警稍后重试"))
		return "", false
	}

	username, decErr := utils.DecodeEncryptedUsername(encUsername)
	if decErr != nil {
		logger.Infof(ctx, "face_verify rejected: reason=decrypt_failed")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户名解析失败"))
		return "", false
	}

	username = strings.TrimSpace(username)
	if username == "" {
		logger.Infof(ctx, "face_verify rejected: reason=invalid_username")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户名解析失败"))
		return "", false
	}
	ctx.Set(faceVerifyEncUsernameCtxKey, encUsername)
	return username, true
}

func normalizeEncryptedUsername(value string) string {
	trimmed := strings.TrimSpace(value)
	// 兼容参数带双引号的情况："YWRtaW4"
	return strings.Trim(trimmed, "\"")
}

func getDelQRCodeKeyCompatible(ctx context.Context, rdb *redis.Client, key string) (string, error) {
	val, err := rdb.GetDel(ctx, key).Result()
	if err == nil || err == redis.Nil {
		return val, err
	}

	if !isRedisGetDelUnsupportedErr(err) {
		return "", err
	}

	// 兼容低版本 Redis（不支持 GETDEL）
	val, err = rdb.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	if delErr := rdb.Del(ctx, key).Err(); delErr != nil {
		return "", delErr
	}
	return val, nil
}

func markQRCodeScannedIfPresent(reqCtx context.Context, ginCtx *gin.Context) {
	raw, exists := ginCtx.Get(faceVerifyEncUsernameCtxKey)
	if !exists {
		return
	}
	encUsername, ok := raw.(string)
	if !ok || strings.TrimSpace(encUsername) == "" {
		return
	}
	rdb := database.GetRedis()
	if rdb == nil {
		logger.Errorf(ginCtx, "redis not initialized, skip set qrcode scanned flag")
		return
	}
	if err := rdb.Set(reqCtx, qrCodeScannedKeyPrefix+encUsername, "1", qrCodeScannedKeyTTL).Err(); err != nil {
		logger.Errorf(ginCtx, "set qrcode scanned flag failed: usernameEnc=%s err=%v", encUsername, err)
	}
}

func isRedisGetDelUnsupportedErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "getdel") && strings.Contains(msg, "unknown command")
}

func readUserPhotoOrRespond(ctx *gin.Context, maxUploadBytes int64) (*multipart.FileHeader, []byte, bool) {
	fileHeader, err := ctx.FormFile("user_photo")
	if err != nil {
		// 兼容旧字段名
		fileHeader, err = ctx.FormFile("file")
		if err != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请上传图片文件(user_photo)"))
			return nil, nil, false
		}
	}

	f, err := fileHeader.Open()
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "读取上传文件失败"))
		return nil, nil, false
	}
	defer func() { _ = f.Close() }()

	uploadedBytes, err := readAllWithLimit(f, maxUploadBytes)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return nil, nil, false
	}
	return fileHeader, uploadedBytes, true
}

func enrollUserPhotoOrRespond(reqCtx context.Context, ginCtx *gin.Context, userRepo dao.UserRepository, u *model.User, fileHeader *multipart.FileHeader) (string, bool) {
	client := cos.GetClient()
	if client == nil {
		ginCtx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "文件上传服务暂不可用"))
		return "", false
	}

	uploadFile, uploadHeader, err := reopenMultipartForUpload(fileHeader)
	if err != nil {
		ginCtx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "读取上传文件失败"))
		return "", false
	}
	defer func() { _ = uploadFile.Close() }()

	fileURL, _, err := client.UploadFile(reqCtx, uploadFile, uploadHeader, "image", "user-avatar", uint64(u.ID))
	if err != nil {
		logger.Errorf(ginCtx, "upload avatar failed: %v", err)
		ginCtx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "上传头像失败"))
		return "", false
	}

	u.UserPhoto = fileURL
	if err := userRepo.Update(reqCtx, u); err != nil {
		logger.Errorf(ginCtx, "update user avatar failed: %v", err)
		ginCtx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "写入用户头像失败"))
		return "", false
	}

	return fileURL, true
}

func safeOK(r *facecheck.CompareResult) bool {
	if r == nil {
		return false
	}
	return r.OK
}

func safeScore(r *facecheck.CompareResult) float64 {
	if r == nil {
		return 0
	}
	return r.Score
}

func safeDistance(r *facecheck.CompareResult) float64 {
	if r == nil {
		return 0
	}
	return r.Distance
}

func safeDistanceSquared(r *facecheck.CompareResult) float64 {
	if r == nil {
		return 0
	}
	return r.DistanceSquared
}

func safeNumFaces1(r *facecheck.CompareResult) int {
	if r == nil {
		return 0
	}
	return r.NumFaces1
}

func safeNumFaces2(r *facecheck.CompareResult) int {
	if r == nil {
		return 0
	}
	return r.NumFaces2
}

func safeBackend(r *facecheck.CompareResult) string {
	if r == nil {
		return ""
	}
	return r.Backend
}

func validateUploadedPhotoHasFace(reqCtx context.Context, ginCtx *gin.Context, uploadedBytes []byte) bool {
	hasFace, _, faceErr := facecheck.HasFaceBytes(reqCtx, uploadedBytes)
	if faceErr != nil {
		logger.Errorf(ginCtx, "face detect failed: %v", faceErr)
		ginCtx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "人脸检测失败"))
		return false
	}
	if !hasFace {
		ginCtx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "未检测到人脸"))
		return false
	}
	return true
}

func readAllWithLimit(r io.Reader, limit int64) ([]byte, error) {
	lr := &io.LimitedReader{R: r, N: limit}
	b, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) >= limit {
		return nil, fmt.Errorf("image too large (limit=%d bytes)", limit)
	}
	return b, nil
}

func reopenMultipartForUpload(h *multipart.FileHeader) (multipart.File, *multipart.FileHeader, error) {
	f, err := h.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("open multipart upload file failed: %w", err)
	}
	return f, h, nil
}

// isAllowedFileType 检查是否为允许的文件类型
//func isAllowedFileType(contentType string, fileType string) bool {
//	switch fileType {
//	case "image":
//		allowedTypes := []string{
//			"image/jpeg",
//			"image/jpg",
//			"image/png",
//			"image/gif",
//			"image/webp",
//			"image/bmp",
//			"image/svg+xml",
//		}
//		for _, t := range allowedTypes {
//			if contentType == t {
//				return true
//			}
//		}
//		return false
//	case "audio":
//		allowedTypes := []string{
//			"audio/mpeg",
//			"audio/mp3",
//			"audio/wav",
//			"audio/wave",
//			"audio/x-wav",
//			"audio/ogg",
//			"audio/aac",
//			"audio/mp4",
//			"audio/m4a",
//			"application/octet-stream",
//		}
//		for _, t := range allowedTypes {
//			if contentType == t {
//				return true
//			}
//		}
//		return false
//	case "video":
//		allowedTypes := []string{
//			"video/mp4",
//			"video/mpeg",
//			"video/quicktime",
//			"video/x-msvideo",
//			"video/webm",
//			"video/ogg",
//		}
//		for _, t := range allowedTypes {
//			if contentType == t {
//				return true
//			}
//		}
//		return false
//	case "document":
//		allowedTypes := []string{
//			"application/pdf",
//			"application/msword",
//			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
//			"application/vnd.ms-excel",
//			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
//			"application/vnd.ms-powerpoint",
//			"application/vnd.openxmlformats-officedocument.presentationml.presentation",
//			"text/plain",
//			"text/csv",
//			"application/zip",
//			"application/x-zip-compressed",
//			"application/x-rar-compressed",
//			"application/octet-stream",
//		}
//		for _, t := range allowedTypes {
//			if contentType == t {
//				return true
//			}
//		}
//		return false
//	case "other":
//		// 其他类型允许所有
//		return true
//	default:
//		return false
//	}
//}
