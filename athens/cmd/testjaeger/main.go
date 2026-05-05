package main

import (
	"context"
	"fmt"

	"contrib.go.opencensus.io/exporter/jaeger"
	"go.opencensus.io/trace"
)

func main() {
	ex, err := jaeger.NewExporter(jaeger.Options{
		Endpoint: "http://localhost:14268",
		OnError: func(err error) {
			fmt.Println("OnError:", err)
		},
		Process: jaeger.Process{
			ServiceName: "athens-endpoint-test",
		},
	})
	if err != nil {
		fmt.Println("NewExporter error:", err)
		return
	}
	trace.RegisterExporter(ex)
	trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})

	ctx := context.Background()
	ctx, span := trace.StartSpan(ctx, "test.endpoint")
	span.AddAttributes(trace.StringAttribute("purpose", "test endpoint param"))
	span.End()
	ex.Flush()

	fmt.Println("Span sent with Endpoint")
}
