# Running the API

Use `make up` followed by `make serve` to run Go on the host. The server
installs the schema and listens on `http://127.0.0.1:8088`. In a second terminal,
try the requests below. All examples use the Compose defaults.

## Docker only

Docker Compose can build the Go binary and run it with PostgreSQL and Redis.
The container runs as UID 65532. Only loopback ports are published.

```sh
docker compose --profile app up --build --detach --wait
curl -fsS http://127.0.0.1:8088/readyz
```

To run the driver in the API container and copy its results to the host,

```sh
docker compose --profile app exec -T api flashsale bench
docker compose --profile app exec -T api flashsale verify -live -html runs/report.html -md runs/report.md
mkdir -p runs/docker
docker compose --profile app cp api:/work/runs/. runs/docker/
```

Copy results before removing the container. `docker compose --profile app down`
removes the containers while keeping PostgreSQL data. The container benchmark
runs the same HTTP handler on a private listener inside the container. The
published experiments used a host Go process, so their timings include the
host-to-container connection path.

## Try a one-unit sale

The commands use a fresh sale ID. To test another strategy, change
`atomic` to `for_update` or `optimistic` when creating the sale.

```sh
base=http://127.0.0.1:8088
id="demo-$(date +%s)"
sale="$base/v1/sales/$id"
curl -i "$base/v1/sales" -H 'Content-Type: application/json' \
  -d "{\"id\":\"$id\",\"strategy\":\"atomic\",\"stock\":1}"
curl -i -X PUT "$sale/reservations/alex"   # 201 reserved
curl -i -X PUT "$sale/reservations/alex"   # 200 replayed, same ticket
curl -i -X PUT "$sale/reservations/sam"    # 409 sold_out
curl -i "$sale/reservations/alex"          # 200 committed receipt
curl -i "$sale/audit"                      # 200 reconciled stock
```

A successful PUT returns a per-sale ticket and the number of lost version
comparisons on this request.

```json
{"outcome":"reserved","ticket":1,"version_conflicts":0}
```

A sold-out response has no ticket. A replay returns the original ticket.
The pair `(sale ID, buyer ID)` is the idempotency key, and each buyer can
reserve at most one unit per sale.

## Contract

| Request | Response |
| --- | --- |
| `POST /v1/sales` | 201 with the sale and a `Location` header. 409 `sale_exists` for a reused sale ID. |
| `GET /v1/sales/{id}` | 200 with stock, remaining units and version. `X-Inventory-Source` is `redis` or `postgres`. This display may lag the ledger. |
| `PUT /v1/sales/{id}/reservations/{buyer}` | Empty body. 201 `reserved`, 200 `replayed`, or 409 `sold_out`. |
| `GET /v1/sales/{id}/reservations/{buyer}` | Read PostgreSQL without reserving. 200 with `buyer` and `ticket`, or 404 `receipt_not_found` if no committed receipt is visible. |
| `GET /v1/sales/{id}/audit` | PostgreSQL snapshot. Check `ok`, `violations`, `issued`, `distinct_buyers`, `distinct_tickets` and `oversold_units`. |
| `GET /healthz` | Process liveness. |
| `GET /readyz` | Dependency flags. A missing PostgreSQL schema or lost connection gives 503. Redis can be degraded while reservations still work. |
| `GET /metrics` | JSON counters since the API process started. Includes peak in-flight reservation handlers, failures, conflicts, deadlocks and cache failures. |

IDs must be 1–64 ASCII characters, start with a letter or digit, and contain
only letters, digits, hyphens or underscores. Stock must be an integer from
1 through 100,000. Creation accepts a single JSON object up to 4 KiB. Unknown
fields and invalid input return 400. A missing JSON content type returns 415.
Requests for a missing sale return 404. The receipt lookup uses the same
missing-receipt error for unknown sales and unknown buyers.

The API returns a small JSON error such as `{"error":"timeout"}`. A database
deadlock returns 503 `deadlock` and a deadline can return 504 `timeout`.
A timeout or network error can leave the result uncertain. First read the
receipt. To continue the purchase, retry the PUT using the same sale and
buyer. An immediate 404 cannot rule out an in-flight commit. The
[recorded timeout](../evidence/interrupted/README.md) shows this case.

## Configuration and troubleshooting

| Setting | Default |
| --- | --- |
| `DATABASE_URL` | `postgres://flashsale:flashsale@127.0.0.1:55432/flashsale?sslmode=disable` |
| `REDIS_URL` | `redis://127.0.0.1:56379/0` |
| `serve -addr` | `127.0.0.1:8088` |
| `serve -pool` and `bench -pool` | 32 |
| `POSTGRES_MAX_CONNECTIONS` | 100 for the Compose PostgreSQL service. `make compare` sets it to 550. |
| API request deadline | 15 seconds |
| Redis operation budget / display TTL | 250 ms / 15 seconds |

- Use a dedicated database. The example credentials and unauthenticated
  endpoints are for local development. With external services, export
  `DATABASE_URL` and `REDIS_URL` before running host commands. Run
  `make migrate` before calling the standalone `bench` command.
- Use `make help` or `bin/flashsale bench -h` to inspect commands and flags.
  `make build` creates the binary. The migrations are embedded in it.
- The driver warms one HTTP socket per buyer. The same process also serves
  the other ends of these connections. If preflight reports too many open
  files, check `ulimit -n`. A limit of 4096 is sufficient for the published
  workloads. The Compose API sets a limit of 16384.
- For a Redis outage, the API falls back to PostgreSQL. The benchmark requires
  Redis and rejects cache errors to keep measured workloads comparable.
- A rejected benchmark saves any available partial evidence next to the
  requested file with a run-specific `.failed.json.gz` suffix. The command
  exits nonzero. Resolve the failure and repeat the entire run. Avoid
  combining samples from incomplete and complete runs.
