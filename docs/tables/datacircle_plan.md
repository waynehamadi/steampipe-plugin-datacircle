# Table: datacircle_plan

Search every plan on Datacircle, from `GET /plans`. Each row is one plan.

Give `api`, `query` or both:

- `api`: only this API's plans, by the API's slug or name, like `email-finder`.
- `query`: words that must all be in the provider's or plan's name, like `bright data`.
- `sort`: `score` (best first, the default), `provider` (A to Z) or `price` (lowest first).

The table reads 50 plans a call. The search stops at the query's `limit` or at the last plan.

## Examples

### The cheapest email finder plans

```sql
select provider, plan, per_thousand, score
from datacircle_plan
where api = 'email-finder' and sort = 'price'
limit 10;
```

### A provider's plans on every API

```sql
select api_name, plan, score, per_thousand
from datacircle_plan
where query = 'bright data';
```
