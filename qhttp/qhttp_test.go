package qhttp

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opentracing/opentracing-go"

	"gopkg.qsoa.cloud/tracer"
)

// A trace header the tracer cannot parse must not run the handler twice.
func TestServeHTTPRunsHandlerOnce(t *testing.T) {
	buf := &bytes.Buffer{}
	opentracing.SetGlobalTracer(tracer.New(buf))
	t.Cleanup(func() { opentracing.SetGlobalTracer(opentracing.NoopTracer{}) })

	for name, hdr := range map[string]http.Header{
		"no trace headers":  {},
		"malformed trace":   {"X-Trace-Id": {"zz"}},
		"malformed span id": {"X-Trace-Id": {"1"}, "X-Span-Id": {"zz"}},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			s := &qHttp{mux: http.NewServeMux()}
			s.mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				calls++
				_, _ = io.WriteString(w, "body")
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header = hdr
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if calls != 1 || rec.Body.String() != "body" {
				t.Errorf("handler ran %d times, body %q; want once, %q", calls, rec.Body.String(), "body")
			}
		})
	}
}
