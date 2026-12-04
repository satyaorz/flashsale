# Flashsale

A Go experiment comparing three PostgreSQL reservation strategies on one hot SKU.
Each of 500 buyers tries to reserve one of 50 units. Each strategy must produce
exactly 50 durable receipts, 450 sold-out responses and zero oversold units.
The experiment also measures request latency, version conflicts and deadlocks.

The local services run on loopback. Use `make up` to start PostgreSQL 17 on port
55432 and Redis 7 on 56379. Use `make down` to stop them. The PostgreSQL volume
persists across runs.
