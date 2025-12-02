# Squid Log Exporter

Prometheus exporter for Squid access logs with support for domain-level metrics, custom labels, client/subnet tracking, and position tracking.

## Features

- ✅ **Counter metrics** - Proper monotonically increasing counters for rate/increase calculations
- ✅ **Position tracking** - Incremental log parsing (no re-parsing on restart)
- ✅ **Log rotation support** - Automatic detection via inode tracking
- ✅ **Configurable log formats** - Supports standard Squid and custom formats
- ✅ **All domains tracking** - Basic metrics for every domain (requests, bytes, HTTP categories)
- ✅ **Monitored domains** - Extended metrics with custom labels and latency tracking
- ✅ **Client/Subnet tracking** - Track requests and bandwidth per IP or subnet
- ✅ **Pattern matching** - Bulk configuration via wildcards
- ✅ **Performance metrics** - P50/P90/P95/P99 latency, cache hit ratio
- ✅ **Team/Service labels** - Cost allocation and team dashboards
- ✅ **Health checks** - Kubernetes-ready `/health` and `/ready` endpoints
- ✅ **Self-monitoring** - Exporter metrics for observability
- ✅ **"Other" aggregation** - No data loss when max_domains is reached

## Metrics

### Global Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `squid_log_connections_total` | Counter | Total number of connections |
| `squid_log_request_duration_seconds_total` | Counter | Total request duration by interval |
| `squid_log_cache_status_total` | Counter | Requests by cache status (HIT/MISS/etc) |
| `squid_log_http_responses_total` | Counter | HTTP responses by status code and category |

**Note:** All global metrics are Counters. Use `rate()` or `increase()` in PromQL queries.

### All Domains Metrics (Basic)

Basic tracking for all domains (up to `max_domains`). Provides overview without custom labels.

| Metric | Labels | Description |
|--------|--------|-------------|
| `squid_log_all_domains_requests_total` | `host`, `port` | Total requests |
| `squid_log_all_domains_http_responses_total` | `host`, `port`, `category` | HTTP responses by category (2xx, 4xx, 5xx) |
| `squid_log_all_domains_bytes_total` | `host`, `port`, `direction` | Bytes transferred (in/out) |

**Note:**
- When `max_domains` limit is reached, additional domains are aggregated into a special `{host="__other__",port="0"}` metric
- Use this to monitor if you need to increase `max_domains`
- Monitored domains are always tracked individually, regardless of `max_domains`

### Monitored Domains Metrics (Extended)

Full tracking with custom labels for your most important domains. Includes detailed HTTP codes and latency percentiles.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `squid_log_monitored_domains_requests_total` | Counter | `host`, `port`, *custom labels* | Total requests with business context |
| `squid_log_monitored_domains_http_responses_total` | Counter | `host`, `port`, `code`, `category`, *custom labels* | Detailed HTTP responses with exact codes |
| `squid_log_monitored_domains_bytes_total` | Counter | `host`, `port`, `direction`, *custom labels* | Bytes transferred (in/out) |
| `squid_log_monitored_domains_duration_seconds_avg` | Gauge | `host`, `port`, *custom labels* | Average latency |
| `squid_log_monitored_domains_duration_seconds_p50` | Gauge | `host`, `port`, *custom labels* | Median latency |
| `squid_log_monitored_domains_duration_seconds_p90` | Gauge | `host`, `port`, *custom labels* | 90th percentile latency |
| `squid_log_monitored_domains_duration_seconds_p95` | Gauge | `host`, `port`, *custom labels* | 95th percentile latency |
| `squid_log_monitored_domains_duration_seconds_p99` | Gauge | `host`, `port`, *custom labels* | 99th percentile latency |
| `squid_log_monitored_domains_cache_hit_ratio` | Gauge | `host`, `port`, *custom labels* | Cache effectiveness (0-1) |

### Client Tracking Metrics (Optional)

Per-client IP tracking. ⚠️ **High cardinality** - only enable if you understand the implications.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `squid_log_client_requests_total` | Counter | `client_ip` | Total requests per client IP |
| `squid_log_client_bytes_total` | Counter | `client_ip`, `direction` | Bytes transferred per client IP |

### Subnet Tracking Metrics (Recommended)

Per-subnet tracking. Much lower cardinality than per-client tracking.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `squid_log_subnet_requests_total` | Counter | `subnet` | Total requests per subnet |
| `squid_log_subnet_bytes_total` | Counter | `subnet`, `direction` | Bytes transferred per subnet |

**Example:**
```promql
# Top 10 subnets by request rate
topk(10, rate(squid_log_subnet_requests_total[5m]))

# Bandwidth per subnet (Mbps)
sum by(subnet) (rate(squid_log_subnet_bytes_total[5m]) * 8 / 1000000)
```

### Exporter Self-Monitoring Metrics

Metrics about the exporter itself for operational visibility.

| Metric | Type | Description |
|--------|------|-------------|
| `squid_log_exporter_lines_parsed_total` | Counter | Total log lines successfully parsed |
| `squid_log_exporter_lines_failed_total` | Counter | Total log lines that failed parsing |
| `squid_log_exporter_parse_duration_seconds` | Histogram | Time spent parsing log file |
| `squid_log_exporter_position_save_errors_total` | Counter | Position file save errors |
| `squid_log_exporter_last_parse_timestamp_seconds` | Gauge | Unix timestamp of last successful parse |

**Example queries:**
```promql
# Parse success rate
rate(squid_log_exporter_lines_parsed_total[5m]) / 
(rate(squid_log_exporter_lines_parsed_total[5m]) + rate(squid_log_exporter_lines_failed_total[5m]))

# Time since last successful parse
time() - squid_log_exporter_last_parse_timestamp_seconds

# Parse duration (95th percentile)
histogram_quantile(0.95, rate(squid_log_exporter_parse_duration_seconds_bucket[5m]))
```

## Installation

### Build from source
```bash
git clone https://github.com/espenas/squid-log-exporter.git
cd squid-log-exporter
go build -o squid-log-exporter ./cmd/squid-log-exporter
```

### Install
```bash
# Create user
sudo useradd --system --no-create-home --shell /bin/false squid-exporter

# Install binary
sudo cp squid-log-exporter /usr/local/bin/
sudo chmod +x /usr/local/bin/squid-log-exporter

# Create directories
sudo mkdir -p /etc/squid-log-exporter
sudo mkdir -p /var/lib/squid-log-exporter
sudo chown squid-exporter:squid-exporter /var/lib/squid-log-exporter
sudo chmod 755 /var/lib/squid-log-exporter

# Install config
sudo cp examples/config.yaml /etc/squid-log-exporter/config.yaml

# Install systemd service
sudo cp deployments/systemd/squid-log-exporter.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable squid-log-exporter
sudo systemctl start squid-log-exporter
```

## Configuration

### Basic Configuration

Create `/etc/squid-log-exporter/config.yaml`:
```yaml
global:
  track_all_domains: true    # Basic tracking for all domains
  max_domains: 10000         # Limit to prevent memory issues
  
  # Client/Subnet tracking (optional)
  enable_client_tracking: false  # ⚠️ High cardinality!
  enable_subnet_tracking: true   # ✅ Recommended
  subnet_mask: 24                # /24 for IPv4 (256 IPs per subnet)
  subnet_ipv6_mask: 64           # /64 for IPv6

monitored_domains:
  - host: "api.example.com"
    port: "443"
    labels:
      team: "backend"
      service: "api"
      environment: "prod"
      critical: "true"

  - host: "web.example.com"
    port: "443"
    labels:
      team: "frontend"
      service: "web"
      environment: "prod"

domain_patterns:
  - pattern: "*.prod.example.com"
    labels:
      environment: "prod"

  - pattern: "*.dev.example.com"
    labels:
      environment: "dev"
```

### Client/Subnet Tracking

⚠️ **Cardinality Warning**: Client IP tracking creates one time series per unique IP address.

**Cardinality comparison** (10,000 unique IPs):

| Type | Time Series | Recommendation |
|------|-------------|----------------|
| Client IP | ~20,000 | ⚠️ Only for small environments |
| Subnet /24 | ~80 | ✅ **RECOMMENDED** |
| Subnet /20 | ~20 | ✅ Very large networks |
| Subnet /16 | ~4 | ✅ Extreme aggregation |

**Configuration examples:**

```yaml
# Recommended: Subnet tracking only
global:
  enable_client_tracking: false
  enable_subnet_tracking: true
  subnet_mask: 24           # /24 = 256 IPs per subnet
  subnet_ipv6_mask: 64

# Advanced: Both (only if you have capacity)
global:
  enable_client_tracking: true
  enable_subnet_tracking: true
  subnet_mask: 24
```

### Health Check Endpoints

The exporter provides Kubernetes-ready health check endpoints:

- **`GET /health`** - Liveness probe (returns 200 if server is running)
- **`GET /ready`** - Readiness probe (checks log file accessibility)
- **`GET /metrics`** - Prometheus metrics
- **`GET /`** - Info page with links

**Kubernetes example:**
```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 9448
  initialDelaySeconds: 10
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /ready
    port: 9448
  initialDelaySeconds: 5
  periodSeconds: 5
```

### Custom Labels

You can define any custom labels you want. Common examples:

- `team` - Team ownership (backend, frontend, data, etc.)
- `service` - Service name (api, web, cache, etc.)
- `environment` - Environment (prod, staging, dev)
- `critical` - Business criticality (true/false)
- `cost_center` - For cost allocation
- `region` - Geographical region

Custom labels appear in all `squid_log_monitored_domains_*` metrics.

### Log Format Configuration

#### Default (Standard Squid Native Format)

No configuration needed! The exporter uses standard Squid access.log format by default.

#### Custom Log Format

If your Squid uses a custom log format, you can configure it:
```yaml
global:
  track_all_domains: true

log_format:
  type: "custom"
  fields:
    timestamp: 0
    duration: 1
    client_ip: 2
    result_code: 3
    bytes: 4
    method: 5
    url: 6
    hierarchy: 7
    content_type: 8
  timestamp_format: "2006-01-02T15:04:05.000"
  duration_unit: "ms"
```

## Usage
```bash
squid-log-exporter \
  --listen-address=:9448 \
  --log-file=/var/log/squid/access.log \
  --config=/etc/squid-log-exporter/config.yaml \
  --position-file=/var/lib/squid-log-exporter/position.json \
  --interval=60s
```

### Command-line Options

| Flag | Default | Description |
|------|---------|-------------|
| `--listen-address` | `:9448` | HTTP server listen address |
| `--metrics-path` | `/metrics` | Path to expose metrics |
| `--log-file` | `/var/log/squid/access.log` | Squid access log file path |
| `--config` | `/etc/squid-log-exporter/config.yaml` | Configuration file path |
| `--position-file` | `/var/lib/squid-log-exporter/position.json` | Position tracking file |
| `--interval` | `60s` | Log parsing interval |
| `--version` | - | Show version information |

## Prometheus Configuration
```yaml
scrape_configs:
  - job_name: 'squid-log-exporter'
    static_configs:
      - targets: ['localhost:9448']
    scrape_interval: 60s  # Match your --interval setting
```

## Example Queries

### Basic Queries (All Domains)
```promql
# Top 10 domains by request rate
topk(10, rate(squid_log_all_domains_requests_total{host!="__other__"}[5m]))

# Total bandwidth by domain
topk(10, sum by(host) (rate(squid_log_all_domains_bytes_total[1h])))

# Error rate per domain
sum by(host) (rate(squid_log_all_domains_http_responses_total{category=~"4xx|5xx"}[5m]))
```

### Client/Subnet Tracking
```promql
# Top 10 clients by request rate
topk(10, rate(squid_log_client_requests_total[5m]))

# Top 10 subnets by bandwidth (Mbps)
topk(10, sum by(subnet) (rate(squid_log_subnet_bytes_total[5m]) * 8 / 1000000))

# Subnet with most errors
topk(5, rate(squid_log_subnet_requests_total[5m]))
```

### Advanced Queries (Monitored Domains)
```promql
# Request rate per team
sum by(team) (rate(squid_log_monitored_domains_requests_total[5m]))

# Error rate for critical services
(
  sum(rate(squid_log_monitored_domains_http_responses_total{critical="true",category=~"4xx|5xx"}[5m]))
  /
  sum(rate(squid_log_monitored_domains_http_responses_total{critical="true"}[5m]))
) * 100

# P95 latency for production services
squid_log_monitored_domains_duration_seconds_p95{environment="prod"}

# Cache hit ratio for critical services
squid_log_monitored_domains_cache_hit_ratio{critical="true"}
```

### Exporter Health Monitoring
```promql
# Alert: Parsing has stopped
ALERT ExporterNotParsing
IF time() - squid_log_exporter_last_parse_timestamp_seconds > 300
FOR 5m
LABELS { severity="critical" }
ANNOTATIONS {
  summary = "Squid log exporter has not parsed logs in 5+ minutes"
}

# Alert: High parse failure rate
ALERT HighParseFailures
IF rate(squid_log_exporter_lines_failed_total[5m]) > 10
FOR 5m
LABELS { severity="warning" }
ANNOTATIONS {
  summary = "Squid log exporter has high parse failure rate"
}

# Alert: Slow parsing
ALERT SlowParsing
IF histogram_quantile(0.95, rate(squid_log_exporter_parse_duration_seconds_bucket[5m])) > 10
FOR 5m
LABELS { severity="warning" }
ANNOTATIONS {
  summary = "Squid log parsing is taking too long"
}
```

## Troubleshooting

### Check Health
```bash
# Liveness check
curl http://localhost:9448/health
# Expected: OK

# Readiness check
curl http://localhost:9448/ready
# Expected: Ready
```

### Check Exporter Metrics
```bash
# Parse statistics
curl -s localhost:9448/metrics | grep squid_log_exporter

# Should show:
# squid_log_exporter_lines_parsed_total 12345
# squid_log_exporter_lines_failed_total 2
# squid_log_exporter_last_parse_timestamp_seconds 1732800000
```

### Check Client/Subnet Tracking
```bash
# Verify client tracking is working
curl -s localhost:9448/metrics | grep "squid_log_client_requests_total{" | head -5

# Verify subnet tracking is working
curl -s localhost:9448/metrics | grep "squid_log_subnet_requests_total{" | head -5
```

### Common Issues

**Problem**: No client/subnet metrics appearing
```
Solution: Check config and logs
1. Verify enable_client_tracking or enable_subnet_tracking is true
2. Check logs: journalctl -u squid-log-exporter | grep tracking
   Should show: "Client IP tracking: true" or "Subnet tracking: enabled"
3. Wait for next parse cycle (default 60 seconds)
4. Verify client_ip field is in your log format
```

**Problem**: Too many time series from client tracking
```
Solution: Switch to subnet tracking
  enable_client_tracking: false
  enable_subnet_tracking: true
  subnet_mask: 24  # Or higher (20, 16) for more aggregation
```

**Problem**: Exporter not parsing logs
```
Solution: Check exporter health metrics
  curl -s localhost:9448/metrics | grep last_parse_timestamp
  
If timestamp is old:
1. Check log file permissions
2. Check for errors in journalctl -u squid-log-exporter -n 50
3. Verify log file path is correct
```

**Problem**: High parse failure rate
```
Solution: Check log format configuration
1. View a sample log line: head -1 /var/log/squid/access.log
2. Verify log_format.fields matches your actual format
3. Check parse errors: journalctl -u squid-log-exporter | grep "failed to parse"
```

## Metric Naming Standard

⚠️ **Important**: This exporter uses `squid_log_*` prefix to avoid conflicts with the existing [squid_exporter](https://github.com/boynux/squid-exporter) which reads directly from Squid.

- `squid_log_*` - Metrics from Squid **access logs** (this exporter)
- `squid_*` - Metrics from Squid **directly** (other exporters)

This allows running both exporters simultaneously without metric collision.

## License

GNU General Public License v3.0

## Contributing

Pull requests are welcome! Please ensure:
- Code follows existing style
- Tests pass
- Documentation is updated
