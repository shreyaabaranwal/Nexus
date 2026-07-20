package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

// This file is the single source of truth for every metric NEXUS
// exposes — collectors are defined once here and imported wherever
// they're incremented, rather than declared ad-hoc in each package.
// That keeps /metrics output predictable and makes it obvious what's
// actually instrumented versus what isn't.
var (
    JobExecutions = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "nexus_job_executions_total",
        Help: "Total number of job executions, labeled by outcome.",
    }, []string{"outcome"}) // outcome: "success", "failed", "policy_denied"

    JobDuration = promauto.NewHistogram(prometheus.HistogramOpts{
        Name: "nexus_job_duration_seconds",
        Help: "Job execution duration in seconds.",
        // Buckets tuned for short sandboxed commands (sub-second to
        // ~30s) rather than Prometheus's default buckets, which top out
        // assuming much longer-running operations.
        Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
    })

    QueueDepth = promauto.NewGauge(prometheus.GaugeOpts{
        Name: "nexus_queue_depth",
        Help: "Current number of tasks waiting in the pending queue.",
    })

    PolicyDenials = promauto.NewCounter(prometheus.CounterOpts{
        Name: "nexus_policy_denials_total",
        Help: "Total number of commands rejected by policy validation.",
    })

    ActiveContainers = promauto.NewGauge(prometheus.GaugeOpts{
        Name: "nexus_active_containers",
        Help: "Current number of containers currently in use (acquired, not idle).",
    })
)