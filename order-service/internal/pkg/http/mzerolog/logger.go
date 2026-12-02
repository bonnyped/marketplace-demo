package mzerolog

import (
	"net/http"
	"strings"
	"time"

	"github.com/bonnyped/order-service/internal/pkg/http/httph"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type middleware struct {
	log zerolog.Logger

	fromOptions struct {
		skipper func(r *http.Request) bool
	}
}

func (m *middleware) Callback(c *gin.Context) {
	const tailSuccess, tailFail = "with no error", "(or aborted) with error"

	sTime := time.Now()
	c.Next()
	execTime := time.Since(sTime)

	err := httph.ErrorGet(c.Request)
	if m.fromOptions.skipper(c.Request) {
		return
	}

	var msg strings.Builder
	msg.Grow(len(c.Request.Method) + 1 + len(c.Request.RequestURI) + len(tailFail))
	msg.WriteString(c.Request.Method)
	msg.WriteByte(' ')
	msg.WriteString(c.Request.RequestURI)
	msg.WriteString(" finished ")

	var ev *zerolog.Event
	if err != nil {
		ev = m.log.Error()
		msg.WriteString(tailFail)
	} else {
		ev = m.log.Debug()
		msg.WriteString(tailSuccess)
	}

	ev.Err(err)
	ev.Ctx(c.Request.Context())
	ev.Str("exec_time", execTime.String())
	ev.Str("client_ip", c.ClientIP())
	if status := httph.ErrorGetStatusCode(c.Request); status > 0 {
		ev.Int("http_status_code", status)
	}
	ev.Msg(msg.String())
}

func NewMiddleware(opts ...Option) gin.HandlerFunc {
	m := middleware{
		log: log.Logger,
	}
	m.fromOptions.skipper = defaultSkipper

	for _, opt := range opts {
		opt(&m)
	}

	return m.Callback
}

func defaultSkipper(_ *http.Request) bool {
	return false
}
