package mtracelog

import (
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

const fieldTraceID = "trace_id"

type Hook struct{}

func (Hook) Run(e *zerolog.Event, _ zerolog.Level, _ string) {
	span := trace.SpanFromContext(e.GetCtx())

	if span.SpanContext().IsValid() {
		e.Str(fieldTraceID, span.SpanContext().TraceID().String())
	}
}
