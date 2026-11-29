package datacircle

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func tableDatacircleAPI(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "datacircle_api",
		Description: "Every GTM API on Datacircle, with its plans, its providers and its best plan.",
		List: &plugin.ListConfig{
			Hydrate: listDatacircleAPI,
		},
		Columns: []*plugin.Column{
			column("slug", proto.ColumnType_STRING, "slug", "The API's slug, like email-finder: datacircle_best's api_slug."),
			column("api_name", proto.ColumnType_STRING, "api", "The API's name, like Employee email."),
			column("plans", proto.ColumnType_INT, "plans", "How many plans the API has."),
			column("providers", proto.ColumnType_INT, "providers", "How many providers sell the API."),
			column("best_provider", proto.ColumnType_STRING, "bestProvider", "The provider of the API's best plan."),
			column("best_plan", proto.ColumnType_STRING, "bestPlan", "The API's best plan."),
			column("best_score", proto.ColumnType_DOUBLE, "bestScore", "The best plan's score out of 100."),
			column("best_per_thousand", proto.ColumnType_DOUBLE, "bestPerThousand", "What 1,000 results cost on the best plan, in dollars."),
			column("sheet_page", proto.ColumnType_STRING, "sheetPage", "The API's sheet on datacircle.dev, every plan."),
			column("best_page", proto.ColumnType_STRING, "bestPage", "The API's best plans on datacircle.dev."),
		},
	}
}

func listDatacircleAPI(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	var apis []map[string]any
	if err := get(ctx, d, "/apis", nil, &apis); err != nil {
		plugin.Logger(ctx).Error("datacircle_api.list", "error", err)
		return nil, err
	}
	for _, api := range apis {
		row := map[string]any{}
		for key, value := range api {
			row[key] = value
		}
		if best, ok := api["best"].(map[string]any); ok {
			row["bestProvider"], row["bestPlan"], row["bestScore"], row["bestPerThousand"] =
				best["provider"], best["plan"], best["score"], best["perThousand"]
		}
		d.StreamListItem(ctx, row)
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}
