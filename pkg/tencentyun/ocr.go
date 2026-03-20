package tencentyun

import (
	"context"
	"encoding/base64"
	"github.com/pkg/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tcerrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/regions"
	ocr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ocr/v20181119"
	"io"
	"strings"
)

func OCR(ctx context.Context, secretID, secretKey string, file io.Reader) (*ocr.GeneralBasicOCRResponseParams, error) {
	client, err := ocr.NewClient(
		common.NewCredential(secretID, secretKey),
		regions.Beijing,
		profile.NewClientProfile(),
	)
	if err != nil {
		return nil, errors.Wrap(err, "tencentyun ocr new client error")
	}

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return nil, errors.Wrap(err, "tencentyun ocr read body error")
	}

	var (
		fileBase64   = base64.StdEncoding.EncodeToString(fileBytes)
		languageType = "zh"
	)

	ocrRequest := ocr.NewGeneralBasicOCRRequest()
	ocrRequest.ImageBase64 = &fileBase64
	ocrRequest.LanguageType = &languageType

	ocrResponse, err := client.GeneralBasicOCRWithContext(ctx, ocrRequest)
	if err != nil {
		return nil, errors.Wrap(err, "tencentyun ocr general error")
	}

	return ocrResponse.Response, nil
}

// OCRText 图片识别并返回所有的文本内容
func OCRText(ctx context.Context, secretID, secretKey string, file io.Reader) (string, error) {
	ocrResponse, err := OCR(ctx, secretID, secretKey, file)
	if err != nil {
		return "", errors.Wrap(err, "tencentyun ocr error")
	}

	var textBuilder strings.Builder

	for _, textDetection := range ocrResponse.TextDetections {
		textBuilder.WriteString(*textDetection.DetectedText)
	}

	return textBuilder.String(), nil
}

func OCRErrCodeIs(err error, code string) bool {
	var tcErr *tcerrors.TencentCloudSDKError
	return errors.As(err, &tcErr) && tcErr.Code == code
}
