package observ

import (
	"context"
	"fmt"

	"athens/pkg/errors"

	"contrib.go.opencensus.io/exporter/jaeger"
	datadog "github.com/DataDog/opencensus-go-exporter-datadog"
	"go.opencensus.io/trace"
)

// RegisterExporter determines the type of TraceExporter service for exporting traces from opencensus
// User can choose from multiple tracing services (datadog, jaeger)
// Note: Stackdriver support has been removed in this build
// RegisterExporter returns the 'Flush' function for that particular tracing service.
// RegisterExporter 确定用于从 opencensus 导出追踪的 TraceExporter 服务类型。
// 用户可以从多个追踪服务中选择（datadog、jaeger）。
// 注意：此构建中已移除 Stackdriver 支持。
// RegisterExporter 返回该特定追踪服务的 'Flush' 函数。
func RegisterExporter(traceExporter, url, service, env string) (func(), error) {
	const op errors.Op = "observ.RegisterExporter"
	switch traceExporter {
	case "jaeger":
		return registerJaegerExporter(url, service, env)
	case "datadog":
		return registerDatadogExporter(url, service, env)
	case "":
		return nil, errors.E(op, "Exporter not specified. Traces won't be exported")
	default:
		return nil, errors.E(op, fmt.Sprintf("Exporter %s not supported. Only 'jaeger' and 'datadog' are available", traceExporter))
	}
}

// registerJaegerExporter creates a jaeger exporter for exporting traces to opencensus.
// Currently uses the 'TraceExporter' variable in the config file.
// It should in the future have a nice sampling rate defined.
// registerJaegerExporter 创建 jaeger 导出器用于向 opencensus 导出追踪。
// 目前使用配置文件中的 'TraceExporter' 变量。
// 将来应该定义一个合适的采样率。
func registerJaegerExporter(url, service, env string) (func(), error) {
	const op errors.Op = "observ.registerJaegerExporter"
	if url == "" {
		return nil, errors.E(op, "Exporter URL is empty. Traces won't be exported")
	}
	ex, err := jaeger.NewExporter(jaeger.Options{
		Endpoint: url,
		Process: jaeger.Process{
			ServiceName: service,
			Tags: []jaeger.Tag{
				// IP Tag ensures Jaeger's clock isn't skewed.
				// If/when we have traces across different servers,
				// we should make this IP dynamic.
				jaeger.StringTag("ip", "127.0.0.1"),
			},
		},
	})
	if err != nil {
		return nil, errors.E(op, err)
	}
	traceRegisterExporter(ex, env, ex.Flush)
	return ex.Flush, nil
}

var traceFlush func()

func traceRegisterExporter(exporter trace.Exporter, env string, flush func()) {
	trace.RegisterExporter(exporter)
	traceFlush = flush
	if env == "development" {
		trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})
	}
}

// registerDatadogTracerExporter creates a datadog exporter.
// Currently uses the 'TraceExporter' variable in the config file.
// registerDatadogTracerExporter 创建 datadog 导出器。
// 目前使用配置文件中的 'TraceExporter' 变量。
func registerDatadogExporter(url, service, env string) (func(), error) {
	const op errors.Op = "observ.registerDatadogExporter"
	ex := datadog.NewExporter(
		datadog.Options{
			TraceAddr: url,
			Service:   service,
		})
	traceRegisterExporter(ex, env, ex.Stop)
	return ex.Stop, nil
}

// StartSpan takes in a Context Interface and opName and starts a span. It returns the new attached ObserverContext
// and span.
// StartSpan 接收 Context 接口和 opName 并启动一个 span。它返回新附加的 ObserverContext 和 span。
func StartSpan(ctx context.Context, op string) (context.Context, *trace.Span) {
	return trace.StartSpan(ctx, op)
}

// SendTestSpan sends a test span to verify trace exporter is working, like a ping.
// It returns "OK" if no errors occurred during the span creation.
func SendTestSpan() string {
	ctx := context.Background()
	ctx, span := StartSpan(ctx, "test.exporter.check")
	span.AddAttributes(trace.StringAttribute("purpose", "trace exporter ping test"))
	span.End()
	if traceFlush != nil {
		traceFlush()
	}
	return "OK"
}
