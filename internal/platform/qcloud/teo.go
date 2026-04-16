package qcloud

import (
	"errors"

	"git.ghink.net/ghink/PurgeCDNCache/internal/logger"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tencentCloudSDKErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	teo "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"
	"go.uber.org/zap"
)

func (c *Client) purgeTEORaw(
	id string,
	purgeType string,
	method string,
	targets []string,
) bool {
	// Construct request
	request := teo.NewCreatePurgeTaskRequest()
	request.ZoneId = &id
	request.Type = &purgeType
	request.Method = &method
	request.Targets = common.StringPtrs(targets)

	// Send request
	response, err := c.TEO.CreatePurgeTask(request)
	if tencentCloudSDKError, ok := errors.AsType[*tencentCloudSDKErrors.TencentCloudSDKError](err); ok {
		logger.L.Warn(
			"failed to purge qcloud EdgeOne cache due to an API error",
			zap.Error(err),
			zap.Strings("targets", targets),
			zap.String("type", purgeType),
			zap.String("method", method),
			zap.String("request_id", tencentCloudSDKError.GetRequestId()),
			zap.String("code", tencentCloudSDKError.GetCode()),
			zap.String("message", tencentCloudSDKError.GetMessage()),
		)
		return false
	}
	if err != nil {
		logger.L.Error("failed to purge qcloud EdgeOne cache", zap.Error(err))
		return false
	}

	logger.L.Debug("purged qcloud EdgeOne cache",
		zap.Strings("targets", targets),
		zap.String("type", purgeType),
		zap.String("method", method),
		zap.String("response", response.ToJsonString()),
	)

	logger.L.Info("purged qcloud EdgeOne cache", zap.Strings("targets", targets))
	return true
}

func (c *Client) PurgeTEOPrefix(
	id string,
	method string,
	targets []string,
) bool {
	return c.purgeTEORaw(id, TEOTypePurgePrefix, method, targets)
}

func (c *Client) PurgeTEOUrl(
	id string,
	method string,
	targets []string,
) bool {
	return c.purgeTEORaw(id, TEOTypePurgeUrl, method, targets)
}
