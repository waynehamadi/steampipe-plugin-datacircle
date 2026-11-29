# Datacircle plugin for Steampipe

Find the best GTM APIs. We benchmark all the GTM APIs and we put the results on our website: https://datacircle.dev

This [Steampipe](https://steampipe.io) plugin puts Datacircle's open API, https://api.datacircle.dev/v1, in four SQL tables. You need no key and no account.

| Table | What the table gives | Call |
| --- | --- | --- |
| `datacircle_api` | Every GTM API on Datacircle, with the API's slug, number of plans, number of providers and best plan | `GET /apis` |
| `datacircle_best` | One API's plans, sorted by score out of 100, best first, 50 at most | `GET /apis/{slug}/best` |
| `datacircle_plan` | Plans that match a provider or plan name, on all APIs or on one API. Sort by score, provider or price | `GET /plans` |
| `datacircle_provider` | The APIs a provider sells, the provider's rank on each API and the provider's best plan there | `GET /providers/{slug}` |

## Install

Download the plugin for your computer from the [latest release](https://github.com/waynehamadi/steampipe-plugin-datacircle/releases/latest). Steampipe runs the plugin as a local plugin:

```bash
mkdir -p ~/.steampipe/plugins/local/datacircle ~/.steampipe/config
curl -sL https://github.com/waynehamadi/steampipe-plugin-datacircle/releases/latest/download/steampipe-plugin-datacircle_linux_amd64.gz \
  | gunzip > ~/.steampipe/plugins/local/datacircle/datacircle.plugin
chmod +x ~/.steampipe/plugins/local/datacircle/datacircle.plugin
curl -sL https://raw.githubusercontent.com/waynehamadi/steampipe-plugin-datacircle/main/config/datacircle.spc \
  > ~/.steampipe/config/datacircle.spc
```

On a Mac with an Apple chip, swap `linux_amd64` for `darwin_arm64`. On an Intel Mac, swap `linux_amd64` for `darwin_amd64`. On a Linux ARM computer, use `linux_arm64`.

The config file holds one connection:

```hcl
connection "datacircle" {
  plugin = "local/datacircle"
}
```

To build the plugin from source instead, run `make install`. You need Go 1.26 or later.

## Query

```bash
steampipe query
```

Every API, the APIs with the most plans first:

```sql
select slug, api_name, plans, best_provider, best_score
from datacircle_api
order by plans desc;
```

The best plans for one API. Give `api_slug`:

```sql
select rank, provider, plan, score, per_thousand, page
from datacircle_best
where api_slug = 'email-finder'
order by rank
limit 5;
```

The cheapest plans of one API. Give `api`, `query` or both:

```sql
select provider, plan, per_thousand, score
from datacircle_plan
where api = 'email-finder' and sort = 'price'
limit 10;
```

A provider on every API the provider sells. Give `slug`:

```sql
select api_name, rank, best_plan, best_score, best_per_thousand
from datacircle_provider
where slug = 'bright-data'
order by rank;
```

Each plan row has a `data` column: all the plan's fields from the API, as JSON. The plan's `page` on datacircle.dev lists every field too. An unknown slug gets no data from the API. The query then fails with the API's error message.

[The tables' docs](docs/tables) list every column.

## Network

Each table makes HTTPS GET requests to https://api.datacircle.dev/v1 and nothing else. The requests hold only the query's own values: no key, nothing from your other tables. The API takes up to 60 calls a minute from one IP address. The plugin makes one call a second at most. On a wait request from the API, the plugin waits once. A search of `datacircle_plan` reads 50 plans a call. The search stops at the query's `limit` or at the last plan.

## Links

- Datacircle: https://datacircle.dev
- The API: https://datacircle.dev/api
- The API's spec: https://api.datacircle.dev/v1/openapi.json
- Every field, explained: https://datacircle.dev/fields

MIT license.
