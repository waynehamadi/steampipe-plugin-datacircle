# Table: datacircle_best

Who is best for one API, from `GET /apis/{slug}/best`: the API's plans sorted by Datacircle's score out of 100, best first, 50 at most.

Give `api_slug`. `datacircle_api` gives every slug.

## Examples

### The five best email finder plans

```sql
select rank, provider, plan, score, per_thousand, page
from datacircle_best
where api_slug = 'email-finder'
order by rank
limit 5;
```

### What each plan charges when the plan finds nothing

```sql
select provider, plan, per_thousand, not_found_per_thousand
from datacircle_best
where api_slug = 'phone-finder'
order by rank;
```

### Every field of the best plan

```sql
select jsonb_pretty(data)
from datacircle_best
where api_slug = 'email-finder'
limit 1;
```
