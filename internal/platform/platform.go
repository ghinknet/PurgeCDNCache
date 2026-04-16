package platform

import (
	"git.ghink.net/ghink/PurgeCDNCache/internal/config"
	"git.ghink.net/ghink/PurgeCDNCache/internal/logger"
	"git.ghink.net/ghink/PurgeCDNCache/internal/platform/qcloud"
	"go.uber.org/zap"
)

var qcloudClient *qcloud.Client

func InitPlatforms() {
	var err error

	// Init qcloud
	if config.Get().Platform.QCloud != nil {
		qcloudClient, err = qcloud.CreateQCloudClient()
		if err != nil {
			logger.L.Warn("failed to init qcloud client, qcloud platform will be unavailable", zap.Error(err))
		}
	}
}

func Purge() bool {
	// Global flag
	allTaskDone := true

	// Purge qcloud
	if qcloudClient != nil {
		// Purge CDN
		if qcloudClient.CDN != nil {
			// Paths
			for _, path := range config.Get().Platform.QCloud.CDN.Paths {
				allTaskDone = allTaskDone && qcloudClient.PurgeCDNPath(
					path.Paths, path.FlushType, path.UrlEncode, path.Area)
			}

			// Urls
			for _, url := range config.Get().Platform.QCloud.CDN.Urls {
				allTaskDone = allTaskDone && qcloudClient.PurgeCDNUrl(url.Urls, url.UrlEncode, url.Area)
			}
		}

		// Purge TEO
		if qcloudClient.TEO != nil {
			for _, zone := range config.Get().Platform.QCloud.EdgeOne.Zones {
				// Prefixes
				for _, prefix := range zone.Prefixes {
					allTaskDone = allTaskDone && qcloudClient.PurgeTEOPrefix(zone.ID, prefix.Method, prefix.Targets)
				}

				// Urls
				for _, url := range zone.Urls {
					allTaskDone = allTaskDone && qcloudClient.PurgeTEOUrl(zone.ID, url.Method, url.Targets)
				}
			}
		}
	}

	return allTaskDone
}
