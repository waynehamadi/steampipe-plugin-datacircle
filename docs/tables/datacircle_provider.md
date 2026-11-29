# Table: datacircle_provider

One provider on every API the provider sells, from `GET /providers/{slug}`. Each row is one API, with the provider's rank on the API and the provider's best plan there.

Give `slug`: the provider's slug, like `bright-data`, or the provider's name, like `Bright Data`.

## Examples

### Where a provider ranks

```sql
select api_name, rank, plans, best_plan, best_score
from datacircle_provider
where slug = 'bright-data'
order by rank;
```

### The provider's best plan on each API, with the plan's page

```sql
select api_name, best_plan, best_per_thousand, best_plan_page
from datacircle_provider
where slug = 'bright-data';
```
