# mars-bench

A benchmark tool for testing Firestore MongoDB (MongoDB-compatible) performance with configurable workloads and detailed latency metrics.

## Build

```bash
go build -o mars-bench ./cmd/mars-bench/
```

## Usage

mars-bench has three subcommands: `generate`, `bench`, and `report`.

```bash
# Generate sample data and create indexes
./mars-bench generate -c benchmark.yaml

# Run benchmark workloads
./mars-bench bench -c benchmark.yaml

# Verbose output (periodic progress during generate, live QPS/latency during bench)
./mars-bench generate -c benchmark.yaml -v
./mars-bench bench -c benchmark.yaml -v

# Log every executed query with resolved parameters
./mars-bench bench -c benchmark.yaml --log-queries

# Analyze a single result
./mars-bench report results-2024-06-01T12-00-00.json

# Compare two results side-by-side
./mars-bench report baseline.json candidate.json
```

### Global flags

| Flag | Default | Description |
|------|---------|-------------|
| `-c, --config` | `benchmark.yaml` | Config file path |
| `-v, --verbose` | `false` | Verbose output (periodic stats during generate, live QPS/latency during bench) |

### Bench flags

| Flag | Default | Description |
|------|---------|-------------|
| `-o, --output` | `results-<timestamp>.json` | Output file for results JSON |
| `--log-queries` | `false` | Print every executed query with resolved parameters |

## Configuration

Copy `benchmark.yaml.example` to `benchmark.yaml` and edit to match your environment.

### Connection

```yaml
connection:
  uri: "mongodb://localhost:27017"
  database: "benchmark_db"
  connect_timeout: "10s"
  socket_timeout: "30s"
  max_conn_idle_time: "5m"
  min_pool_size: 10
  max_pool_size: 200
```

| Field | Default | Description |
|-------|---------|-------------|
| `uri` | — | MongoDB connection URI (required) |
| `database` | — | Target database name (required) |
| `connect_timeout` | `10s` | Timeout for initial connection |
| `socket_timeout` | `30s` | Per-operation timeout (client-level `SetTimeout`) |
| `max_conn_idle_time` | `0` (disabled) | Max time a connection can sit idle before being closed |
| `min_pool_size` | `10` | Minimum connections in the pool |
| `max_pool_size` | `200` | Maximum connections in the pool |

### Data generation

The `generate` command populates a collection with realistic order documents using [gofakeit](https://github.com/brianvoe/gofakeit). Enum fields (e.g. `currency`, `channel_code`, `pay_status`) can be overridden via the `schema` section to control the set of allowed values.

After inserting data, the command automatically creates indexes derived from the `bench.operations` config (if present). Index creation uses a 30-minute timeout independent of the client-level socket timeout, so large collections won't time out.

```yaml
generate:
  collection: "orders"
  count: 1000000
  batch_size: 500
  concurrency: 10
  schema:
    currency:
      type: "enum"
      values: ["USD", "EUR", "JPY", "CNY"]
    channel_code:
      type: "enum"
      values: ["google", "apple", "admob", "stripe", "paypal"]
    pay_status:
      type: "enum"
      values: ["2000", "3000", "4000"]
    send_status:
      type: "enum"
      values: ["1000", "2000", "3000"]
    is_test:
      type: "enum"
      values: ["N", "Y"]
    merchant_shop_code:
      type: "enum"
      values: ["mpsen", "mislen", "game1", "game2"]
    merchant_shop_server_type:
      type: "enum"
      values: ["all", "ios", "android"]
```

| Field | Default | Description |
|-------|---------|-------------|
| `collection` | — | Target collection name |
| `count` | — | Number of documents to generate |
| `batch_size` | `500` | Documents per insert batch |
| `concurrency` | `10` | Parallel insert workers |
| `schema` | — | Optional enum overrides (only `type: "enum"` fields are used) |

### Automatic index creation

When `bench.operations` is defined in the config, `generate` automatically creates indexes after data insertion based on the operation types:

| Operation type | Index created |
|----------------|---------------|
| `point_read`, `batch_read`, `batch_delete` | Single-field index on `key_field` (skipped if `_id`) |
| `query`, `query_count` | Compound index from `filter` fields + `sort` fields |
| `multi_query` | Single-field index on `hash_key` |

### Benchmark workloads

The `bench` command runs a mix of read/write operations with configurable weights, concurrency, and rate limiting.

```yaml
bench:
  collection: "orders"
  concurrency: 50
  duration: "1m"
  rate_limit: 0         # 0 = unlimited
  warmup: "5s"
  sample_size: 5000
  op_timeout: "30s"
  operations:
    - type: "point_read"
      weight: 40
      params:
        key_field: "order_id"
        projected_fields: ["order_id", "amount", "user_id", "pay_status"]
    - type: "query"
      weight: 25
      params:
        filter:
          user_id: { source: "sample" }
          pay_status: { source: "values", values: ["3000"] }
        sort: { placed_time: 1 }
        limit: 30
    - type: "single_write"
      weight: 15
      params:
        mode: "insert"
```

| Field | Default | Description |
|-------|---------|-------------|
| `collection` | — | Target collection |
| `concurrency` | `10` | Parallel workers |
| `duration` | — | Test duration (e.g. `1m`, `30s`). Either `duration` or `operation_count` is required |
| `operation_count` | — | Total operations to execute (alternative to `duration`) |
| `rate_limit` | `0` | Max operations/sec (0 = unlimited) |
| `warmup` | — | Warmup period before collecting metrics |
| `sample_size` | `10000` | Documents to pre-load for query parameter sampling |
| `op_timeout` | `30s` | Per-operation context timeout (prevents in-flight ops from hanging after benchmark ends) |

### Operation types

| Type | Description | Key params |
|------|-------------|------------|
| `point_read` | Read a single document by key | `key_field`, `projected_fields` |
| `batch_read` | Read multiple documents by key | `key_field`, `batch_size` |
| `query` | Find with filter, sort, limit | `filter`, `sort`, `limit` |
| `query_count` | Count documents matching a filter | `filter` |
| `multi_query` | Parallel queries by hash key | `hash_key`, `hash_key_count`, `concurrency`, `limit` |
| `single_write` | Insert or upsert one document | `mode` (`insert` or `upsert`) |
| `batch_write` | Insert a batch of documents | — |
| `batch_delete` | Delete multiple documents by key | `key_field`, `batch_size` |
| `scan` | Full collection scan with limit | `limit` |
| `scan_count` | Count all documents | — |
| `parallel_scan` | Segmented parallel scan | `segments`, `limit` |

### Report

The `bench` command writes results to a JSON file (`results-<timestamp>.json`). Use `report` to display or compare results.

```bash
# Single result summary
./mars-bench report results.json

# Side-by-side comparison (e.g. before/after migration)
./mars-bench report baseline.json candidate.json
```

Use `-o` on the `bench` command to specify a custom output file:

```bash
./mars-bench bench -c benchmark.yaml -o baseline.json
```

## Project structure

```
cmd/mars-bench/          CLI entry point (Cobra commands)
internal/
  config/                YAML config loading and validation
  datagen/               Document generators (gofakeit-based OrderGenerator)
  driver/                MongoDB client wrapper with connection pool tuning
  metrics/               HDR histogram collector, live stats printer
  report/                JSON result output and comparison formatting
  workload/              Benchmark engine, operation types, sampler, index derivation
```

## Running tests

```bash
go test ./...
```

Integration tests (require a running MongoDB instance):

```bash
go test ./internal/ -tags=integration -count=1
```
