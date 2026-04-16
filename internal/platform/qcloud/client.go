package qcloud

import (
	"git.ghink.net/ghink/PurgeCDNCache/internal/config"
	cdn "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdn/v20180606"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	teo "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"
)

type Client struct {
	CDN *cdn.Client
	TEO *teo.Client
}

func CreateQCloudClient() (client *Client, err error) {
	// Construct qcloud client config
	clientCredential := common.NewCredential(
		config.Get().Platform.QCloud.Credentials.SecretID,
		config.Get().Platform.QCloud.Credentials.SecretKey,
	)

	// Create client profile
	teoCPF := profile.NewClientProfile()
	cdnCPF := profile.NewClientProfile()

	// Set QCloud endpoint
	teoCPF.HttpProfile.Endpoint = TEOEndpoint
	cdnCPF.HttpProfile.Endpoint = CDNEndpoint

	// Create TEO client
	var teoClient *teo.Client
	if config.Get().Platform.QCloud.EdgeOne != nil {
		teoClient, err = teo.NewClient(clientCredential, "", teoCPF)
		if err != nil {
			return nil, err
		}
	}

	// Create CDN client
	var cdnClient *cdn.Client
	if config.Get().Platform.QCloud.CDN != nil {
		cdnClient, err = cdn.NewClient(clientCredential, "", cdnCPF)
		if err != nil {
			return nil, err
		}
	}

	return &Client{
		CDN: cdnClient,
		TEO: teoClient,
	}, nil
}
