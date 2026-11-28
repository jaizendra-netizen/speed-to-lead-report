# speed-to-lead-report

A tiny Go library, command-line tool and container image that measures [speed to lead](https://www.onegtmlab.dev/glossary/speed-to-lead):
from a CSV of when each lead arrived and when a person first touched it, it prints the median and 90th-percentile response time
and how many leads were answered inside your target. Unanswered leads count as misses. Offline, no dependencies.
Built by [OneGTMLab](https://www.onegtmlab.dev/glossary/speed-to-lead) (GTM engineering for B2B teams).

## Use

```csv
lead_created,first_touch
2026-11-02T09:00:00Z,2026-11-02T09:02:00Z
2026-11-02T10:00:00Z,2026-11-02T10:10:00Z
2026-11-02T13:00:00Z,
```

```bash
go install github.com/jaizendra-netizen/speed-to-lead-report/cmd/speed-to-lead-report@latest
speed-to-lead-report -sla 5 leads.csv
# leads 3, answered 2, unanswered 1
# median 6.0 min, p90 9.2 min
# within 5 min: 1 of 3 (33%)

docker run --rm -i quay.io/onegtmlab/speed-to-lead-report:1.0.0 -sla 5 < leads.csv
```

Timestamps are RFC 3339. See the [speed to lead glossary entry](https://www.onegtmlab.dev/glossary/speed-to-lead) for why the first
minutes matter.

## Test

```bash
go test ./...
```
