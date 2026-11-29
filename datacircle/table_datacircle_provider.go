package datacircle

import (
	"context"
	"errors"
	"math"
	"net/url"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func tableDatacircleProvider(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "datacircle_provider",
		Description: "One provider on every API it sells: its rank on each and its best plan there.",
		List: &plugin.ListConfig{
			KeyColumns: plugin.SingleColumn("slug"),
			Hydrate:    listDatacircleProvider,
		},
		Columns: []*plugin.Column{
			column("slug", proto.ColumnType_STRING, "givenSlug", "The provider's slug, like bright-data, or its name, like Bright Data. Required."),
			column("provider", proto.ColumnType_STRING, "provider", "The provider's name."),
			column("website", proto.ColumnType_STRING, "website", "The provider's website."),
			column("api_slug", proto.ColumnType_STRING, "slug", "The API's slug, like email-finder."),
			column("api_name", proto.ColumnType_STRING, "api", "The API's name, like Employee email."),
			column("rank", proto.ColumnType_INT, "rank", "The provider's rank on the API, 1 the best."),
			column("plans", proto.ColumnType_INT, "planCount", "How many of the provider's plans the API has."),
			column("best_plan", proto.ColumnType_STRING, "bestPlan", "The provider's best plan on the API."),
			column("best_score", proto.ColumnType_DOUBLE, "bestScore", "That plan's score out of 100."),
			column("best_per_thousand", proto.ColumnType_DOUBLE, "bestPerThousand", "What 1,000 results cost on that plan, in dollars."),
			column("best_plan_page", proto.ColumnType_STRING, "bestPlanPage", "That plan's page on datacircle.dev."),
			column("api_sheet_page", proto.ColumnType_STRING, "sheetPage", "The API's sheet on datacircle.dev, every plan."),
			column("api_best_page", proto.ColumnType_STRING, "bestPage", "The API's best plans on datacircle.dev."),
		},
	}
}

func listDatacircleProvider(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	given := d.EqualsQualString("slug")
	slug := slugify(given)
	if slug == "" {
		return nil, errors.New("datacircle_provider needs a provider's slug or name, like where slug = 'bright-data'")
	}
	var answer struct {
		Provider string           `json:"provider"`
		Website  string           `json:"website"`
		APIs     []map[string]any `json:"apis"`
	}
	if err := get(ctx, d, "/providers/"+url.PathEscape(slug), nil, &answer); err != nil {
		plugin.Logger(ctx).Error("datacircle_provider.list", "slug", given, "error", err)
		return nil, err
	}
	for _, entry := range answer.APIs {
		plans, _ := entry["plans"].([]any)
		row := map[string]any{"givenSlug": given, "provider": answer.Provider, "website": answer.Website, "slug": entry["slug"],
			"api": entry["api"], "rank": entry["rank"], "planCount": len(plans), "sheetPage": entry["sheetPage"],
			"bestPage": entry["bestPage"]}
		// The provider's best plan on the API: its lowest rank, a plan with no rank last.
		best, low := map[string]any(nil), math.Inf(1)
		for _, item := range plans {
			plan, _ := item.(map[string]any)
			if plan == nil {
				continue
			}
			rank, ranked := plan["rank"].(float64)
			if !ranked {
				rank = math.Inf(1)
			}
			if best == nil || rank < low {
				best, low = plan, rank
			}
		}
		if best != nil {
			row["bestPlan"], row["bestScore"], row["bestPerThousand"], row["bestPlanPage"] =
				best["plan"], best["score"], best["perThousand"], best["page"]
		}
		d.StreamListItem(ctx, row)
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}
