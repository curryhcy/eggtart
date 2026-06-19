package tencentyun

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"eggtart-backend/pkg/client/httptrace"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// PutNewRealizationUI 腾讯云cos--流式上传新变现ui模版素材
func PutNewRealizationUI(ctx context.Context, URL, cosSecretID, cosSecretKey, title string, file io.Reader) error {
	u, err := url.Parse(URL)
	if err != nil {
		return err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	_, err = c.Object.Put(ctx, title, file, nil)
	if err != nil {
		return err
	}

	return nil
}

// DelNewRealizationUI 腾讯云cos--流式上传新变现ui模版素材
func DelNewRealizationUI(ctx context.Context, URL, cosSecretID, cosSecretKey, title string) error {
	u, err := url.Parse(URL)
	if err != nil {
		return err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	_, err = c.Object.Delete(ctx, title, nil)
	if err != nil {
		return err
	}

	return nil
}

func PutFile(ctx context.Context, URL, cosSecretID, cosSecretKey, title string, file io.Reader) error {
	u, err := url.Parse(URL)
	if err != nil {
		return err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	_, err = c.Object.Put(ctx, title, file, &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: "text/html; charset=utf-8",
		},
	})

	return err
}

func PutFileWithContentType(ctx context.Context, URL, cosSecretID, cosSecretKey, title string, file io.Reader, contentType string) error {
	u, err := url.Parse(URL)
	if err != nil {
		return err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	var options *cos.ObjectPutOptions

	if contentType != "" {
		options = &cos.ObjectPutOptions{
			ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
				ContentType: contentType,
			},
		}
	}

	_, err = c.Object.Put(ctx, title, file, options)

	return err
}

func GetFileBytes(ctx context.Context, URL, cosSecretID, cosSecretKey, filePath string) ([]byte, error) {
	u, err := url.Parse(URL)
	if err != nil {
		return nil, err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	resp, err := c.Object.Get(ctx, filePath, nil)
	if err != nil {
		return nil, err
	}

	bs, _ := io.ReadAll(resp.Body)
	defer resp.Body.Close() //nolint:errcheck

	return bs, err
}

// IsExistWithPrefix 判断以指定前缀开头的文件是否存在
// filePathPrefix 不应该以斜杆开头
func IsExistWithPrefix(ctx context.Context, URL, cosSecretID, cosSecretKey, filePathPrefix string) (bool, error) {
	u, err := url.Parse(URL)
	if err != nil {
		return false, err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	result, _, err := c.Bucket.Get(ctx, &cos.BucketGetOptions{
		Prefix:  filePathPrefix,
		MaxKeys: 1,
	})
	if err != nil {
		return false, err
	}

	return len(result.Contents) > 0, nil
}

func DeleteFile(ctx context.Context, URL, cosSecretID, cosSecretKey, title string) error {
	u, err := url.Parse(URL)
	if err != nil {
		return err
	}

	b := &cos.BaseURL{BucketURL: u}

	c := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  cosSecretID,
			SecretKey: cosSecretKey,
		}),
	})

	_, err = c.Object.Delete(ctx, title)

	return err
}
