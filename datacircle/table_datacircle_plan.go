package datacircle

import (
	"context"
	"net/url"
	"strconv"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func tableDatacirclePlan(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "datacircle_plan",
		Description: "Search every plan on Datacircle by API, provider or plan name, sorted by score, provider or price.",
		List: &plugin.ListConfig{
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "api", Require: plugin.AnyOf},
				{Name: "query", Require: plugin.AnyOf},
				{Name: "sort", Require: plugin.Optional},
			},
			Hydrate: listDatacirclePlan,
		},
		Columns: append([]*plugin.Column{
			column("api", proto.ColumnType_STRING, "searchApi", "Only this API's plans, by its slug or name, like email-finder. Give api, query or both."),
			column("query", proto.ColumnType_STRING, "searchQuery", "Words that must all be in the provider's or plan's name, like bright data."),
			column("sort", proto.ColumnType_STRING, "searchSort", "score (best first, the default), provider (A to Z) or price (lowest first)."),
		}, planColumns()...),
	}
}

func listDatacirclePlan(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	api, query, sort := d.EqualsQualString("api"), d.EqualsQualString("query"), d.EqualsQualString("sort")
	shown := sort
	if shown == "" {
		shown = "score"
	}
	for offset := 0; ; {
		q := url.Values{"limit": {strconv.FormatInt(limit(d, 50), 10)}, "offset": {strconv.Itoa(offset)}}
		for key, value := range map[string]string{"api": api, "query": query, "sort": sort} {
			if value != "" {
				q.Set(key, value)
			}
		}
		var answer struct {
			Total int              `json:"total"`
			Plans []map[string]any `json:"plans"`
		}
		if err := get(ctx, d, "/plans", q, &answer); err != nil {
			plugin.Logger(ctx).Error("datacircle_plan.list", "api", api, "query", query, "error", err)
			return nil, err
		}
		for _, plan := range answer.Plans {
			if api != "" {
				plan["searchApi"] = api
			}
			if query != "" {
				plan["searchQuery"] = query
			}
			plan["searchSort"] = shown
			d.StreamListItem(ctx, plan)
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
		offset += len(answer.Plans)
		if len(answer.Plans) == 0 || offset >= answer.Total {
			return nil, nil
		}
	}
}
