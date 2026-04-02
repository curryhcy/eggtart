//go:build cgo
// +build cgo

package facecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"image/jpeg"

	"github.com/Kagami/go-face"
	"golang.org/x/image/webp"

	_ "image/gif"
	_ "image/png"
)

const (
	defaultTimeout = 20 * time.Second
	maxImageBytes  = 10 * 1024 * 1024 // 10MB
)

var (
	recOnce sync.Once
	recInst *face.Recognizer
	recErr  error
)

func requiredModelFiles() []string {
	return []string{
		"shape_predictor_5_face_landmarks.dat",
		"dlib_face_recognition_resnet_model_v1.dat",
		"mmod_human_face_detector.dat",
	}
}

func verifyModels(modelsDir string) error {
	for _, name := range requiredModelFiles() {
		p := filepath.Join(modelsDir, name)
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("missing model file: %s (expected in %s)", name, modelsDir)
		}
	}
	return nil
}

func getRecognizer() (*face.Recognizer, error) {
	recOnce.Do(func() {
		modelsDir := strings.TrimSpace(os.Getenv("FACE_MODELS_DIR"))
		if modelsDir == "" {
			modelsDir = "./models"
		}
		if err := verifyModels(modelsDir); err != nil {
			recErr = err
			return
		}
		recInst, recErr = face.NewRecognizer(modelsDir)
	})
	return recInst, recErr
}

func readAllWithLimit(r io.Reader, limit int64) ([]byte, error) {
	lr := &io.LimitedReader{R: r, N: limit}
	b, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) >= limit {
		return nil, fmt.Errorf("payload too large (limit=%d bytes)", limit)
	}
	return b, nil
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// similarityScore 将 squared euclidean distance（sq）换算为 0-100 相似度。
// face_check/main.go 里 tolerance 默认为 0.6（sq 距离阈值）。
func similarityScore(sq float64, tolerance float32) float64 {
	if tolerance <= 0 {
		return 0
	}
	tol := float64(tolerance)
	if sq >= tol {
		return 0
	}
	s := (tol - sq) / tol
	return clamp01(s) * 100
}

func pickFace(faces []face.Face, mode string) (*face.Face, error) {
	if len(faces) == 0 {
		return nil, errors.New("no face found")
	}
	switch strings.ToLower(mode) {
	case "single":
		if len(faces) != 1 {
			return nil, fmt.Errorf("expected 1 face, got %d", len(faces))
		}
		return &faces[0], nil
	case "largest", "":
		bestIdx := 0
		bestArea := -1
		for i, f := range faces {
			r := f.Rectangle
			area := (r.Dx()) * (r.Dy())
			if area > bestArea {
				bestArea = area
				bestIdx = i
			}
		}
		return &faces[bestIdx], nil
	default:
		return nil, fmt.Errorf("unknown mode: %q", mode)
	}
}

func bbox(f face.Face) [4]int {
	r := f.Rectangle
	return [4]int{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y}
}

func isJPEG(imgBytes []byte) bool {
	return len(imgBytes) >= 3 && imgBytes[0] == 0xFF && imgBytes[1] == 0xD8 && imgBytes[2] == 0xFF
}

func maybeConvertWebPToJPEG(imgBytes []byte) ([]byte, bool, error) {
	if len(imgBytes) < 12 {
		return nil, false, nil
	}
	if bytes.Equal(imgBytes[0:4], []byte("RIFF")) && bytes.Equal(imgBytes[8:12], []byte("WEBP")) {
		img, err := webp.Decode(bytes.NewReader(imgBytes))
		if err != nil {
			return nil, false, err
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
			return nil, false, err
		}
		return buf.Bytes(), true, nil
	}

	if isJPEG(imgBytes) {
		return imgBytes, false, nil
	}
	return nil, false, nil
}

func convertAnyToJPEG(imgBytes []byte) ([]byte, bool, error) {
	if isJPEG(imgBytes) {
		return imgBytes, false, nil
	}
	if convertedBytes, converted, err := maybeConvertWebPToJPEG(imgBytes); err != nil {
		return nil, false, err
	} else if converted {
		return convertedBytes, true, nil
	}

	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return nil, false, err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}

func recognizeFaces(rec *face.Recognizer, imgBytes []byte, backend string) ([]face.Face, error) {
	backend = strings.ToLower(strings.TrimSpace(backend))
	switch backend {
	case "cnn":
		return rec.RecognizeCNN(imgBytes)
	case "hog", "":
		return rec.Recognize(imgBytes)
	default:
		return rec.Recognize(imgBytes)
	}
}

// HasFaceBytes 检查图片 bytes 是否检测到人脸（本地 go-face，不请求下游）。
// 返回：是否有人脸、检测到的人脸数量、错误
func HasFaceBytes(ctx context.Context, img []byte) (bool, int, error) {
	_ = ctx
	if len(img) == 0 {
		return false, 0, fmt.Errorf("empty image bytes")
	}
	rec, err := getRecognizer()
	if err != nil {
		return false, 0, err
	}
	b := img
	if converted, did, convErr := convertAnyToJPEG(b); convErr != nil {
		return false, 0, convErr
	} else if did {
		b = converted
	}
	faces, err := recognizeFaces(rec, b, "hog")
	if err != nil {
		return false, 0, err
	}
	return len(faces) > 0, len(faces), nil
}

func fetchToBytes(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: defaultTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("image url returned non-2xx: %s", resp.Status)
	}
	b, err := readAllWithLimit(resp.Body, maxImageBytes)
	if err != nil {
		return nil, err
	}
	// 优先处理 webp->jpeg
	if convertedBytes, converted, convErr := maybeConvertWebPToJPEG(b); convErr != nil {
		return nil, convErr
	} else if converted {
		b = convertedBytes
	}
	// 兜底：其他格式也转成 jpeg，提高 go-face 稳定性
	if convertedBytes, converted, convErr := convertAnyToJPEG(b); convErr != nil {
		return nil, convErr
	} else if converted {
		b = convertedBytes
	}
	return b, nil
}

// CompareUploadRemote 兼容旧调用名：不请求下游，直接本地比对两张上传图片 bytes。
func CompareUploadRemote(ctx context.Context, img1, img2 []byte) (*CompareResult, error) {
	rec, err := getRecognizer()
	if err != nil {
		return nil, err
	}

	b1 := img1
	b2 := img2
	if converted, did, convErr := convertAnyToJPEG(b1); convErr != nil {
		return nil, convErr
	} else if did {
		b1 = converted
	}
	if converted, did, convErr := convertAnyToJPEG(b2); convErr != nil {
		return nil, convErr
	} else if did {
		b2 = converted
	}

	return compareBytes(rec, b1, b2, "largest", "hog", 0.6)
}

// CompareBytesWithURL 使用上传图片 bytes 与线上图片 URL 做比对（不上传图片，不请求下游）。
func CompareBytesWithURL(ctx context.Context, imgBytes []byte, imageURL string) (*CompareResult, error) {
	imageURL = strings.TrimSpace(imageURL)
	if imageURL == "" {
		return nil, fmt.Errorf("missing image url")
	}
	rec, err := getRecognizer()
	if err != nil {
		return nil, err
	}

	b1 := imgBytes
	if converted, did, convErr := convertAnyToJPEG(b1); convErr != nil {
		return nil, convErr
	} else if did {
		b1 = converted
	}

	b2, err := fetchToBytes(ctx, imageURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user_photo: %w", err)
	}

	return compareBytes(rec, b1, b2, "largest", "hog", 0.23)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func compareBytes(rec *face.Recognizer, imgBytes1, imgBytes2 []byte, mode, backend string, tolerance float32) (*CompareResult, error) {
	faces1, err := recognizeFaces(rec, imgBytes1, backend)
	if err != nil {
		return nil, fmt.Errorf("failed to recognize image1: %w", err)
	}
	faces2, err := recognizeFaces(rec, imgBytes2, backend)
	if err != nil {
		return nil, fmt.Errorf("failed to recognize image2: %w", err)
	}

	face1, err := pickFace(faces1, mode)
	if err != nil {
		return nil, fmt.Errorf("image1 face selection failed: %w", err)
	}
	face2, err := pickFace(faces2, mode)
	if err != nil {
		return nil, fmt.Errorf("image2 face selection failed: %w", err)
	}

	sq := face.SquaredEuclideanDistance(face1.Descriptor, face2.Descriptor)
	dist := sq
	// face_check 返回的是 sqrt(sq) 作为 Distance，这里保持一致
	// DistanceSquared 保持 sq
	score := similarityScore(sq, tolerance)
	isPersonOne := sq <= float64(tolerance)

	res := CompareResult{
		OK:              true,
		Score:           score,
		Distance:        dist, // 这里先占位，下面修正为 sqrt
		DistanceSquared: sq,
		IsPersonOne:     isPersonOne,
		NumFaces1:       len(faces1),
		NumFaces2:       len(faces2),
		BBox1:           bbox(*face1),
		BBox2:           bbox(*face2),
		Mode:            mode,
		Backend:         backend,
	}
	// 修正 Distance = sqrt(sq)
	res.Distance = mathSqrt(sq)

	return &res, nil
}

func mathSqrt(x float64) float64 {
	return math.Sqrt(x)
}

// CompareURLRemote 兼容旧调用名：不请求下游，直接下载两张线上图片并本地比对。
func CompareURLRemote(ctx context.Context, imageURL1, imageURL2 string) (*CompareResult, error) {
	imageURL1 = strings.TrimSpace(imageURL1)
	imageURL2 = strings.TrimSpace(imageURL2)
	if imageURL1 == "" || imageURL2 == "" {
		return nil, fmt.Errorf("missing image url")
	}

	rec, err := getRecognizer()
	if err != nil {
		return nil, err
	}

	imgBytes1, err := fetchToBytes(ctx, imageURL1)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch image_url_1: %w", err)
	}
	imgBytes2, err := fetchToBytes(ctx, imageURL2)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch image_url_2: %w", err)
	}

	return compareBytes(rec, imgBytes1, imgBytes2, "largest", "hog", 0.6)
}
