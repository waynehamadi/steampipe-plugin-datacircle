package datacircle

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func tableDatacircleBest(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "datacircle_best",
		Description: "Who is best for an API: its plans by Datacircle's score, best first, 50 at most.",
		List: &plugin.ListConfig{
			KeyColumns: plugin.SingleColumn("api_slug"),
			Hydrate:    listDatacircleBest,
		},
		Columns: append([]*plugin.Column{
			column("api_slug", proto.ColumnType_STRING, "apiSlug", "The API's slug, like email-finder, as datacircle_api gives it. Required."),
		}, planColumns()...),
	}
}

func listDatacircleBest(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	given := d.EqualsQualString("api_slug")
	slug := slugify(given)
	if slug == "" {
		return nil, errors.New("datacircle_best needs an API's slug, like where api_slug = 'email-finder': datacircle_api gives every slug")
	}
	var answer struct {
		Plans []map[string]any `json:"plans"`
	}
	q := url.Values{"limit": {strconv.FormatInt(limit(d, 50), 10)}}
	if err := get(ctx, d, "/apis/"+url.PathEscape(slug)+"/best", q, &answer); err != nil {
		plugin.Logger(ctx).Error("datacircle_best.list", "api_slug", given, "error", err)
		return nil, err
	}
	for _, plan := range answer.Plans {
		plan["apiSlug"] = given
		d.StreamListItem(ctx, plan)
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}
