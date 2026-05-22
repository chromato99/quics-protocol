package log

import (
	"context"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/qlog"
	"github.com/quic-go/quic-go/qlogwriter"
)

func NewQLogTracer() func(context.Context, bool, quic.ConnectionID) qlogwriter.Trace {
	return qlog.DefaultConnectionTracer
}
