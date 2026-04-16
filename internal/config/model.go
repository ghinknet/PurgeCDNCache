package config

type Config struct {
	Log struct {
		File struct {
			All string `mapstructure:"all"`
			Err string `mapstructure:"err"`
		} `mapstructure:"file"`
		MaxSize    int  `mapstructure:"max_size"`
		MaxBackups int  `mapstructure:"max_backups"`
		MaxAge     int  `mapstructure:"max_age"`
		Compress   bool `mapstructure:"compress"`
	} `mapstructure:"log"`
	Platform struct {
		QCloud *struct {
			Credentials struct {
				SecretID  string `mapstructure:"secret_id"`
				SecretKey string `mapstructure:"secret_key"`
			} `mapstructure:"credentials"`
			CDN *struct {
				Paths []struct {
					Paths     []string `mapstructure:"paths"`
					FlushType string   `mapstructure:"flush_type"`
					UrlEncode *bool    `mapstructure:"url_encode"`
					Area      *string  `mapstructure:"area"`
				} `mapstructure:"paths"`
				Urls []struct {
					Urls      []string `mapstructure:"urls"`
					UrlEncode *bool    `mapstructure:"url_encode"`
					Area      *string  `mapstructure:"area"`
				} `mapstructure:"urls"`
			} `mapstructure:"cdn"`
			EdgeOne *struct {
				Zones []struct {
					ID       string `mapstructure:"id"`
					Prefixes []struct {
						Method  string   `mapstructure:"method"`
						Targets []string `mapstructure:"targets"`
					} `mapstructure:"prefixes"`
					Urls []struct {
						Method  string   `mapstructure:"method"`
						Targets []string `mapstructure:"targets"`
					} `mapstructure:"urls"`
				} `mapstructure:"zones"`
			} `mapstructure:"edge_one"`
		} `mapstructure:"qcloud"`
	} `mapstructure:"platform"`
}
