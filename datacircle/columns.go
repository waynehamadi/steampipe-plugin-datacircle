package datacircle

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// column is a column read from one key of a row, which is the API's own JSON object or one made from it.
func column(name string, kind proto.ColumnType, key, description string) *plugin.Column {
	return &plugin.Column{Name: name, Type: kind, Transform: transform.FromField(key), Description: description}
}

// planColumns are a plan's columns, in datacircle_best and datacircle_plan: the keys that choose a plan, then every
// key of the plan as JSON.
func planColumns() []*plugin.Column {
	return []*plugin.Column{
		column("rank", proto.ColumnType_INT, "rank", "The plan's rank on its API, 1 the best."),
		column("provider", proto.ColumnType_STRING, "provider", "The provider's name."),
		column("plan", proto.ColumnType_STRING, "plan", "The plan's name."),
		column("api_name", proto.ColumnType_STRING, "api", "The API's name, like Employee email."),
		column("score", proto.ColumnType_DOUBLE, "score", "Datacircle's score out of 100. Null for a plan we did not test."),
		column("per_thousand", proto.ColumnType_DOUBLE, "perThousand", "What 1,000 results cost on this plan, in dollars."),
		column("not_found_per_thousand", proto.ColumnType_DOUBLE, "notFoundPerThousand", "What 1,000 calls that find nothing cost, in dollars."),
		column("billing", proto.ColumnType_STRING, "billing", "How the plan bills, like monthly or pay as you go."),
		column("pay", proto.ColumnType_DOUBLE, "pay", "What the plan costs, in its currency."),
		column("currency", proto.ColumnType_STRING, "currency", "The currency of pay."),
		column("units", proto.ColumnType_DOUBLE, "units", "How many units the plan gives."),
		column("unit", proto.ColumnType_STRING, "unit", "What the plan counts, like credit or call."),
		column("latency_ms", proto.ColumnType_INT, "latencyMs", "How long a call took in our tests, in milliseconds."),
		column("strengths", proto.ColumnType_JSON, "strengths", "What the plan does well, as a list."),
		column("call", proto.ColumnType_STRING, "call", "The provider's call for this API."),
		column("website", proto.ColumnType_STRING, "website", "The provider's website."),
		column("page", proto.ColumnType_STRING, "page", "The plan's page on datacircle.dev, with every field."),
		column("pricing_page", proto.ColumnType_STRING, "pricingPage", "The provider's pricing page."),
		column("docs", proto.ColumnType_STRING, "docs", "The call's docs."),
		{Name: "data", Type: proto.ColumnType_JSON, Transform: transform.FromValue(), Description: "Every field of the plan, as the API gives it."},
	}
}
