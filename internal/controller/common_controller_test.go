package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"
)

func TestCommonController_QRCode_MissingUsername(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := NewCommonController()
	r := gin.New()
	r.GET("/api/v1/qrcode", ctrl.QRCode)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/qrcode", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp dto.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 400, resp.Code)
	require.Equal(t, "username 不能为空", resp.Message)
}

func TestCommonController_QRCode_ReturnsPNG(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(t)
	database.RDB = redis.NewClient(&redis.Options{Addr: mr.Addr()})

	ctrl := NewCommonController()
	r := gin.New()
	r.GET("/api/v1/qrcode", ctrl.QRCode)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/qrcode?username=test_user", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "image/png", w.Header().Get("Content-Type"))

	// PNG signature: 89 50 4E 47 0D 0A 1A 0A
	body := w.Body.Bytes()
	require.GreaterOrEqual(t, len(body), 8)
	require.Equal(t, []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, body[:8])
}

func TestCommonController_QRCodeScanStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(t)
	database.RDB = redis.NewClient(&redis.Options{Addr: mr.Addr()})

	enc, err := utils.EncodeEncryptedUsername("test_user")
	require.NoError(t, err)

	ctrl := NewCommonController()
	r := gin.New()
	r.GET("/api/v1/qrcode/scan-status", ctrl.QRCodeScanStatus)

	// 未扫描：is_scanned=false
	req := httptest.NewRequest(http.MethodGet, "/api/v1/qrcode/scan-status?username="+enc, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var resp dto.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
	require.Equal(t, "success", resp.Message)
	m := resp.Data.(map[string]any)
	require.Equal(t, false, m["is_scanned"])

	// 扫描：打标后 is_scanned=true
	database.GetRedis().Set(context.Background(), qrCodeScannedKeyPrefix+enc, "1", qrCodeScannedKeyTTL).Err()

	req = httptest.NewRequest(http.MethodGet, "/api/v1/qrcode/scan-status?username="+enc, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	m = resp.Data.(map[string]any)
	require.Equal(t, true, m["is_scanned"])

}

