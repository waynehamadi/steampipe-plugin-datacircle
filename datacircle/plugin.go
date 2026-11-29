// Package datacircle is a Steampipe plugin for Datacircle's open API (https://api.datacircle.dev/v1): find the best GTM
// APIs in SQL. The API needs no key. More at https://datacircle.dev
package datacircle

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

// Plugin gives Steampipe the four tables, each on one call of the API.
func Plugin(ctx context.Context) *plugin.Plugin {
	return &plugin.Plugin{
		Name: "steampipe-plugin-datacircle",
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: ConfigInstance,
		},
		TableMap: map[string]*plugin.Table{
			"datacircle_api":      tableDatacircleAPI(ctx),
			"datacircle_best":     tableDatacircleBest(ctx),
			"datacircle_plan":     tableDatacirclePlan(ctx),
			"datacircle_provider": tableDatacircleProvider(ctx),
		},
	}
}
