package datacircle

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

type datacircleConfig struct {
	// BaseURL is where the tables call, https://api.datacircle.dev/v1 when left out.
	BaseURL *string `hcl:"base_url"`
}

// ConfigInstance is a connection's config, read from its .spc file.
func ConfigInstance() interface{} {
	return &datacircleConfig{}
}

// GetConfig gives a connection's config, its zero value when it has none.
func GetConfig(connection *plugin.Connection) datacircleConfig {
	if connection == nil || connection.GetConfig() == nil {
		return datacircleConfig{}
	}
	config, _ := connection.GetConfig().(datacircleConfig)
	return config
}
