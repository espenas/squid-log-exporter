package metrics

import (
	"sync"
	"time"

	"squid-log-exporter/internal/config"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	// Global metrics
	connectionsTotal       prometheus.Counter
	requestDurationTotal   *prometheus.CounterVec
	cacheStatusTotal       *prometheus.CounterVec
	httpResponsesTotal     *prometheus.CounterVec

	// Basic metrics for ALL domains
	allDomainsRequestsCounter      *prometheus.CounterVec
	allDomainsHTTPResponsesCounter *prometheus.CounterVec
	allDomainsBytesCounter         *prometheus.CounterVec

	// Extended metrics for MONITORED domains (with dynamic labels)
	monitoredDomainsRequestsCounter      *prometheus.CounterVec
	monitoredDomainsHTTPResponsesCounter *prometheus.CounterVec
	monitoredDomainsBytesCounter         *prometheus.CounterVec
	monitoredDomainsAvgDuration          *prometheus.GaugeVec
	monitoredDomainsP50Duration          *prometheus.GaugeVec
	monitoredDomainsP90Duration          *prometheus.GaugeVec
	monitoredDomainsP95Duration          *prometheus.GaugeVec
	monitoredDomainsP99Duration          *prometheus.GaugeVec
	monitoredDomainsCacheHitRatio        *prometheus.GaugeVec

	// Client tracking metrics
	clientRequestsCounter *prometheus.CounterVec
	clientBytesCounter    *prometheus.CounterVec

	// Subnet tracking metrics
	subnetRequestsCounter *prometheus.CounterVec
	subnetBytesCounter    *prometheus.CounterVec

	// Exporter self-monitoring metrics
	exporterLinesParsedTotal  prometheus.Counter
	exporterLinesFailedTotal  prometheus.Counter
	exporterParseDuration     prometheus.Histogram
	exporterPositionSaveErrors prometheus.Counter
	exporterLastSuccessTime   prometheus.Gauge

	// Custom label keys for monitored domains
	customLabelKeys []string

	// Guards concurrent metric updates across overlapping Parse() calls
	mu sync.RWMutex

	// Tracking configuration
	globalConfig *config.GlobalConfig
}

// NewMetrics creates metrics with optional custom label keys
func NewMetrics(customLabelKeys []string, cfg *config.GlobalConfig) *Metrics {
	m := &Metrics{
		customLabelKeys: customLabelKeys,
		globalConfig:    cfg,
	}

	// Initialize client/subnet tracking if enabled
	if cfg.EnableClientTracking {
		m.clientRequestsCounter = prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "squid_log_client_requests_total",
				Help: "Total number of requests per client IP",
			},
			[]string{"client_ip"},
		)

		m.clientBytesCounter = prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "squid_log_client_bytes_total",
				Help: "Total bytes downloaded per client IP",
			},
			[]string{"client_ip"},
		)
	}

	if cfg.EnableSubnetTracking {
		m.subnetRequestsCounter = prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "squid_log_subnet_requests_total",
				Help: "Total number of requests per subnet",
			},
			[]string{"subnet"},
		)

		m.subnetBytesCounter = prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "squid_log_subnet_bytes_total",
				Help: "Total bytes downloaded per subnet",
			},
			[]string{"subnet"},
		)
	}

	// Self-monitoring metrics
	m.exporterLinesParsedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "squid_log_exporter_lines_parsed_total",
			Help: "Total number of log lines successfully parsed",
		},
	)

	m.exporterLinesFailedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "squid_log_exporter_lines_failed_total",
			Help: "Total number of log lines that failed to parse",
		},
	)

	m.exporterParseDuration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "squid_log_exporter_parse_duration_seconds",
			Help:    "Time spent parsing log file",
			Buckets: prometheus.DefBuckets,
		},
	)

	m.exporterPositionSaveErrors = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "squid_log_exporter_position_save_errors_total",
			Help: "Total number of position file save errors",
		},
	)

	m.exporterLastSuccessTime = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "squid_log_exporter_last_parse_timestamp_seconds",
			Help: "Unix timestamp of last successful log parse",
		},
	)

	// Global counters
	m.connectionsTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "squid_log_connections_total",
		Help: "Total number of connections",
	})

	m.requestDurationTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_request_duration_seconds_total",
			Help: "Total request duration in seconds by interval",
		},
		[]string{"interval"},
	)

	m.cacheStatusTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_cache_status_total",
			Help: "Total number of requests by cache status",
		},
		[]string{"status"},
	)

	m.httpResponsesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_http_responses_total",
			Help: "Total number of HTTP responses by status code and category",
		},
		[]string{"code", "category"},
	)

	// All domains metrics
	m.allDomainsRequestsCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_all_domains_requests_total",
			Help: "Total requests for all domains (basic tracking)",
		},
		[]string{"host", "port"},
	)

	m.allDomainsHTTPResponsesCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_all_domains_http_responses_total",
			Help: "HTTP responses for all domains by category",
		},
		[]string{"host", "port", "category"},
	)

	m.allDomainsBytesCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_all_domains_bytes_total",
			Help: "Total bytes downloaded for all domains",
		},
		[]string{"host", "port"},
	)

	// Monitored domains metrics with dynamic custom labels
	// Base labels: host, port + custom labels from config
	monitoredLabels := append([]string{"host", "port"}, customLabelKeys...)

	m.monitoredDomainsRequestsCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_monitored_domains_requests_total",
			Help: "Total requests for monitored domains (extended tracking)",
		},
		monitoredLabels,
	)

	monitoredHTTPLabels := append([]string{"host", "port", "code", "category"}, customLabelKeys...)
	m.monitoredDomainsHTTPResponsesCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_monitored_domains_http_responses_total",
			Help: "HTTP responses for monitored domains with detailed breakdown",
		},
		monitoredHTTPLabels,
	)

	monitoredBytesLabels := append([]string{"host", "port"}, customLabelKeys...)
	m.monitoredDomainsBytesCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "squid_log_monitored_domains_bytes_total",
			Help: "Bytes downloaded for monitored domains",
		},
		monitoredBytesLabels,
	)

	m.monitoredDomainsAvgDuration = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squid_log_monitored_domains_duration_seconds_avg",
			Help: "Average request duration for monitored domains",
		},
		monitoredLabels,
	)

	m.monitoredDomainsP50Duration = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squid_log_monitored_domains_duration_seconds_p50",
			Help: "50th percentile (median) request duration for monitored domains",
		},
		monitoredLabels,
	)

	m.monitoredDomainsP90Duration = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squid_log_monitored_domains_duration_seconds_p90",
			Help: "90th percentile request duration for monitored domains",
		},
		monitoredLabels,
	)

	m.monitoredDomainsP95Duration = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squid_log_monitored_domains_duration_seconds_p95",
			Help: "95th percentile request duration for monitored domains",
		},
		monitoredLabels,
	)

	m.monitoredDomainsP99Duration = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squid_log_monitored_domains_duration_seconds_p99",
			Help: "99th percentile request duration for monitored domains",
		},
		monitoredLabels,
	)

	m.monitoredDomainsCacheHitRatio = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "squid_log_monitored_domains_cache_hit_ratio",
			Help: "Cache hit ratio for monitored domains",
		},
		monitoredLabels,
	)

	// Register all
	prometheus.MustRegister(
		// Global counters
		m.connectionsTotal,
		m.requestDurationTotal,
		m.cacheStatusTotal,
		m.httpResponsesTotal,
		// All domains
		m.allDomainsRequestsCounter,
		m.allDomainsHTTPResponsesCounter,
		m.allDomainsBytesCounter,
		// Monitored domains
		m.monitoredDomainsRequestsCounter,
		m.monitoredDomainsHTTPResponsesCounter,
		m.monitoredDomainsBytesCounter,
		m.monitoredDomainsAvgDuration,
		m.monitoredDomainsP50Duration,
		m.monitoredDomainsP90Duration,
		m.monitoredDomainsP95Duration,
		m.monitoredDomainsP99Duration,
		m.monitoredDomainsCacheHitRatio,
	)

	// Register self-monitoring metrics
	prometheus.MustRegister(
		m.exporterLinesParsedTotal,
		m.exporterLinesFailedTotal,
		m.exporterParseDuration,
		m.exporterPositionSaveErrors,
		m.exporterLastSuccessTime,
	)

	// Register client/subnet metrics if enabled
	if cfg.EnableClientTracking {
		prometheus.MustRegister(m.clientRequestsCounter)
		prometheus.MustRegister(m.clientBytesCounter)
	}

	if cfg.EnableSubnetTracking {
		prometheus.MustRegister(m.subnetRequestsCounter)
		prometheus.MustRegister(m.subnetBytesCounter)
	}

	return m
}

// RecordLineParsed increments the successfully parsed lines counter
func (m *Metrics) RecordLineParsed() {
       m.exporterLinesParsedTotal.Inc()
}

// RecordLineFailed increments the failed lines counter
func (m *Metrics) RecordLineFailed() {
       m.exporterLinesFailedTotal.Inc()
}

// RecordParseDuration records the duration of a parse operation
func (m *Metrics) RecordParseDuration(duration time.Duration) {
       m.exporterParseDuration.Observe(duration.Seconds())
}

// RecordPositionSaveError increments the position save error counter
func (m *Metrics) RecordPositionSaveError() {
       m.exporterPositionSaveErrors.Inc()
}

// RecordSuccessfulParse updates the last successful parse timestamp
func (m *Metrics) RecordSuccessfulParse() {
       m.exporterLastSuccessTime.Set(float64(time.Now().Unix()))
}

// addIfPositive adds value to counter unless it is zero or negative -
// count/requests/bytes values passed into Set*/Update* methods are already
// this tick's increment (Parse only scans newly-read lines), never a
// cumulative total to diff against a previous reading.
func addIfPositive(counter prometheus.Counter, value float64) {
	if value > 0 {
		counter.Add(value)
	}
}

// Global metrics methods
func (m *Metrics) SetConnections(count int) {
	addIfPositive(m.connectionsTotal, float64(count))
}

func (m *Metrics) SetRequestDuration(interval string, count int) {
	addIfPositive(m.requestDurationTotal.WithLabelValues(interval), float64(count))
}

func (m *Metrics) SetCacheStatus(status string, count int) {
	addIfPositive(m.cacheStatusTotal.WithLabelValues(status), float64(count))
}

func (m *Metrics) SetHTTPResponse(code, category string, count int) {
	addIfPositive(m.httpResponsesTotal.WithLabelValues(code, category), float64(count))
}

// UpdateAllDomains updates metrics for all domains tracking
func (m *Metrics) UpdateAllDomains(host, port string, requests, bytesOut float64, responsesByCategory map[string]int) {
	addIfPositive(m.allDomainsRequestsCounter.WithLabelValues(host, port), requests)

	// Only track bytes_out (downloads) - bytes_in is negligible in forward proxy
	addIfPositive(m.allDomainsBytesCounter.WithLabelValues(host, port), bytesOut)

	for category, count := range responsesByCategory {
		addIfPositive(m.allDomainsHTTPResponsesCounter.WithLabelValues(host, port, category), float64(count))
	}
}

// buildLabelValues builds a label values slice in correct order: prefix
// labels (e.g. host, port) followed by custom label keys in stable order.
func (m *Metrics) buildLabelValues(customLabels map[string]string, prefix ...string) []string {
	values := append([]string{}, prefix...)
	for _, key := range m.customLabelKeys {
		values = append(values, customLabels[key])
	}
	return values
}

// UpdateMonitoredDomain updates metrics for monitored domains
func (m *Metrics) UpdateMonitoredDomain(
	host, port string,
	customLabels map[string]string,
	requests, bytesOut float64,
	responsesByCode map[string]map[string]int,
	avgDuration, p50Duration, p90Duration, p95Duration, p99Duration float64,
	cacheHits, cacheMisses int,
) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Build base label values (host, port, custom labels)
	baseLabels := m.buildLabelValues(customLabels, host, port)

	addIfPositive(m.monitoredDomainsRequestsCounter.WithLabelValues(baseLabels...), requests)

	// Only track bytes_out (downloads) - bytes_in is negligible in forward proxy
	addIfPositive(m.monitoredDomainsBytesCounter.WithLabelValues(baseLabels...), bytesOut)

	// HTTP responses
	for code, categories := range responsesByCode {
		for category, count := range categories {
			httpLabels := m.buildLabelValues(customLabels, host, port, code, category)
			addIfPositive(m.monitoredDomainsHTTPResponsesCounter.WithLabelValues(httpLabels...), float64(count))
		}
	}

	// Durations (uses baseLabels - host, port, custom_labels)
	m.monitoredDomainsAvgDuration.WithLabelValues(baseLabels...).Set(avgDuration)
	m.monitoredDomainsP50Duration.WithLabelValues(baseLabels...).Set(p50Duration)
	m.monitoredDomainsP90Duration.WithLabelValues(baseLabels...).Set(p90Duration)
	m.monitoredDomainsP95Duration.WithLabelValues(baseLabels...).Set(p95Duration)
	m.monitoredDomainsP99Duration.WithLabelValues(baseLabels...).Set(p99Duration)

	// Cache hit ratio (uses baseLabels - host, port, custom_labels)
	totalCache := cacheHits + cacheMisses
	if totalCache > 0 {
		ratio := float64(cacheHits) / float64(totalCache)
		m.monitoredDomainsCacheHitRatio.WithLabelValues(baseLabels...).Set(ratio)
	}
}

// UpdateClientAndSubnetMetrics updates client and/or subnet metrics
func (m *Metrics) UpdateClientAndSubnetMetrics(clientIP string, bytes int64) {
       if clientIP == "" || clientIP == "-" {
	       return
       }

       m.mu.Lock()
       defer m.mu.Unlock()

       // Client IP tracking
       if m.globalConfig.EnableClientTracking && m.clientRequestsCounter != nil {
	       m.clientRequestsCounter.WithLabelValues(clientIP).Add(1)

	       if bytes > 0 {
		       m.clientBytesCounter.WithLabelValues(clientIP).Add(float64(bytes))
	       }
       }

       // Subnet tracking
       if m.globalConfig.EnableSubnetTracking && m.subnetRequestsCounter != nil {
	       subnet := m.globalConfig.AggregateToSubnet(clientIP)
	       if subnet != "" {
		       m.subnetRequestsCounter.WithLabelValues(subnet).Add(1)

		       if bytes > 0 {
			       m.subnetBytesCounter.WithLabelValues(subnet).Add(float64(bytes))
		       }
	       }
       }
}

// IsClientOrSubnetTrackingEnabled returns true if either tracking is enabled
func (m *Metrics) IsClientOrSubnetTrackingEnabled() bool {
       return m.globalConfig.EnableClientTracking || m.globalConfig.EnableSubnetTracking
}
