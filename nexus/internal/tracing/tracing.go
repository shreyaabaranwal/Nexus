package tracing

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

// Init sets up the global OpenTelemetry tracer provider, exporting
// spans to Jaeger over OTLP/HTTP. serviceName distinguishes which
// NEXUS binary (ambassador vs coordinator) produced a given span, since
// both will eventually export to the same Jaeger instance.
//
// Returns a shutdown function — callers MUST defer it, otherwise
// buffered spans sitting in the exporter at process exit are lost
// silently rather than flushed.
func Init(ctx context.Context, serviceName, otlpEndpoint string) (func(context.Context) error, error) {
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(otlpEndpoint),
		otlptracehttp.WithInsecure(), // local dev — no TLS to Jaeger
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create otel resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}

// Tracer returns a named tracer — call sites use this to start spans,
// e.g. tracing.Tracer("dispatcher").Start(ctx, "process_task").
func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}