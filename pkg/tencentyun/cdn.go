package tencentyun

import (
	"fmt"

	"github.com/rs/zerolog/log"
	cdn "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdn/v20180606"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

func CdnRefreshUrls(secretID, secretKey string, urls []string) error {
	// 实例化一个认证对象，入参需要传入腾讯云账户 SecretId 和 SecretKey，此处还需注意密钥对的保密
	// 密钥可前往官网控制台 https://console.cloud.tencent.com/cam/capi 进行获取
	credential := common.NewCredential(
		secretID,
		secretKey,
	)
	// 实例化一个client选项，可选的，没有特殊需求可以跳过
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "cdn.tencentcloudapi.com"
	// 实例化要请求产品的client对象,clientProfile是可选的
	client, _ := cdn.NewClient(credential, "", cpf)

	// 实例化一个请求对象,每个接口都会对应一个request对象
	request := cdn.NewPurgeUrlsCacheRequest()

	request.Urls = common.StringPtrs(urls)

	// 返回的resp是一个PurgeUrlsCacheResponse的实例，与请求对象对应
	response, err := client.PurgeUrlsCache(request)
	if err != nil {
		return fmt.Errorf("an API error has returned: %s", err)
	}

	// 输出json格式的字符串回包
	log.Info().Msgf("CdnRefreshUrls res %s", response.ToJsonString()) //logctx_ignore

	return nil
}
