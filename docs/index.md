---
organization: waynehamadi
category: ["saas"]
display_name: Datacircle
name: datacircle
description: Steampipe plugin to query GTM APIs, their plans, prices and scores from Datacircle.
---

# Datacircle + Steampipe

Find the best GTM APIs. We benchmark all the GTM APIs and we put the results on our website: https://datacircle.dev

This plugin puts Datacircle's open API, https://api.datacircle.dev/v1, in four SQL tables. You need no key and no account.

```sql
select rank, provider, plan, score, per_thousand
from datacircle_best
where api_slug = 'email-finder'
order by rank
limit 5;
```

## Documentation

- [datacircle_api](tables/datacircle_api.md)
- [datacircle_best](tables/datacircle_best.md)
- [datacircle_plan](tables/datacircle_plan.md)
- [datacircle_provider](tables/datacircle_provider.md)

## Get started

Download the plugin from the [latest release](https://github.com/waynehamadi/steampipe-plugin-datacircle/releases/latest). Put the file at `~/.steampipe/plugins/local/datacircle/datacircle.plugin`. Put this connection in `~/.steampipe/config/datacircle.spc`:

```hcl
connection "datacircle" {
  plugin = "local/datacircle"
}
```
