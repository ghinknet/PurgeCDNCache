package qcloud

import (
	"errors"

	"git.ghink.net/ghink/PurgeCDNCache/internal/logger"
	cdn "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdn/v20180606"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tencentCloudSDKErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"go.uber.org/zap"
)

func (c *Client) PurgeCDNPath(
	paths []string,
	flushType string,
	urlEncode *bool,
	area *string,
) bool {
	// Construct request
	request := cdn.NewPurgePathCacheRequest()
	request.Paths = common.StringPtrs(paths)
	request.FlushType = &flushType
	request.UrlEncode = urlEncode
	request.Area = area

	// Send request
	response, err := c.CDN.PurgePathCache(request)
	if tencentCloudSDKError, ok := errors.AsType[*tencentCloudSDKErrors.TencentCloudSDKError](err); ok {
		logger.L.Warn(
			"failed to purge qcloud CDN path cache due to an API error",
			zap.Error(err),
			zap.Strings("paths", paths),
			zap.String("flush_type", flushType),
			zap.Boolp("url_encode", urlEncode),
			zap.Stringp("area", area),
			zap.String("request_id", tencentCloudSDKError.GetRequestId()),
			zap.String("code", tencentCloudSDKError.GetCode()),
			zap.String("message", tencentCloudSDKError.GetMessage()),
		)
		return false
	}
	if err != nil {
		logger.L.Error("failed to purge qcloud CDN path cache", zap.Error(err))
		return false
	}

	logger.L.Debug("purged qcloud CDN path cache",
		zap.Strings("paths", paths),
		zap.String("flush_type", flushType),
		zap.Boolp("url_encode", urlEncode),
		zap.Stringp("area", area),
		zap.String("response", response.ToJsonString()),
	)

	logger.L.Info("purged qcloud CDN path cache", zap.Strings("paths", paths))
	return true
}

func (c *Client) PurgeCDNUrl(
	urls []string,
	urlEncode *bool,
	area *string,
) bool {
	// Construct request
	request := cdn.NewPurgeUrlsCacheRequest()
	request.Urls = common.StringPtrs(urls)
	request.UrlEncode = urlEncode
	request.Area = area

	// Send request
	response, err := c.CDN.PurgeUrlsCache(request)
	if tencentCloudSDKError, ok := errors.AsType[*tencentCloudSDKErrors.TencentCloudSDKError](err); ok {
		logger.L.Warn(
			"failed to purge qcloud CDN url cache due to an API error",
			zap.Error(err),
			zap.Strings("urls", urls),
			zap.Boolp("url_encode", urlEncode),
			zap.Stringp("area", area),
			zap.String("request_id", tencentCloudSDKError.GetRequestId()),
			zap.String("code", tencentCloudSDKError.GetCode()),
			zap.String("message", tencentCloudSDKError.GetMessage()),
		)
		return false
	}
	if err != nil {
		logger.L.Error("failed to purge qcloud CDN url cache", zap.Error(err))
		return false
	}

	logger.L.Debug("purged qcloud CDN url cache",
		zap.Strings("urls", urls),
		zap.Boolp("url_encode", urlEncode),
		zap.Stringp("area", area),
		zap.String("response", response.ToJsonString()),
	)

	logger.L.Info("purged qcloud CDN url cache", zap.Strings("urls", urls))
	return true
}
