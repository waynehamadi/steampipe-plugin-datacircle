# Table: datacircle_api

Every GTM API on Datacircle, from `GET /apis`. Each row is one API, with the API's slug, number of plans, number of providers and best plan.

## Examples

### The APIs with the most plans

```sql
select slug, api_name, plans, providers
from datacircle_api
order by plans desc
limit 10;
```

### The best plan of each API, under $5 per 1,000

```sql
select api_name, best_provider, best_plan, best_score, best_per_thousand
from datacircle_api
where best_per_thousand < 5
order by best_score desc;
```
