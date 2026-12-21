package ordershipping

import (
	"context"
	"errors"
	"math"
	"net/http"
	"os"
	"testing"

	"github.com/project-flogo/core/activity"
	"github.com/project-flogo/core/support/log"
	"github.com/project-flogo/core/support/trace"
)

type fakeHost struct{ activity.Host }

func (fakeHost) Name() string { return "QuoteShipping" }

type fakeContext struct {
	activity.Context
	tc trace.TracingContext
}

func (fakeContext) Name() string                              { return "GetCarrierQuote" }
func (fakeContext) ActivityHost() activity.Host               { return fakeHost{} }
func (fakeContext) Logger() log.Logger                        { return log.RootLogger() }
func (c fakeContext) GetTracingContext() trace.TracingContext { return c.tc }

// fakeTracer stands in for the app's tracer: Inject adds a traceparent header, as OpenTelemetry does.
type fakeTracer struct{ injected []string }

func (*fakeTracer) Start() error { return nil }
func (*fakeTracer) Stop() error  { return nil }
func (*fakeTracer) Name() string { return "fake" }
func (*fakeTracer) Extract(trace.CarrierFormat, interface{}) (trace.TracingContext, error) {
	return nil, nil
}
func (t *fakeTracer) Inject(tc trace.TracingContext, _ trace.CarrierFormat, carrier interface{}) error {
	h := "00-" + tc.TraceID() + "-" + tc.SpanID() + "-01"
	carrier.(*http.Request).Header.Set("traceparent", h)
	t.injected = append(t.injected, h)
	return nil
}
func (*fakeTracer) StartTrace(trace.Config, trace.TracingContext) (trace.TracingContext, error) {
	return nil, nil
}
func (*fakeTracer) FinishTrace(trace.TracingContext, error) error { return nil }

var tracer = &fakeTracer{}

func TestMain(m *testing.M) {
	if err := trace.RegisterTracer(tracer); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// fakeSpan records the tags and logs that QuoteShipping adds to the activity's span.
type fakeSpan struct {
	tags map[string]interface{}
	logs []map[string]interface{}
}

func (s *fakeSpan) TraceObject() interface{} { return nil }
func (s *fakeSpan) SetTag(k string, v interface{}) bool {
	s.tags[k] = v
	return true
}
func (s *fakeSpan) SetTags(tags map[string]interface{}) bool {
	for k, v := range tags {
		s.tags[k] = v
	}
	return true
}
func (s *fakeSpan) LogKV(kvs map[string]interface{}) bool {
	s.logs = append(s.logs, kvs)
	return true
}
func (s *fakeSpan) TraceID() string { return "trace-1" }
func (s *fakeSpan) SpanID() string  { return "span-1" }

func TestQuoteShipping(t *testing.T) {
	q, err := QuoteShipping(fakeContext{}, context.Background(), "10115", 2.5)
	if err != nil {
		t.Fatal(err)
	}
	want := Quote{Carrier: "MetroParcel", Cost: 7.99, DeliveryDays: 2, QuotedBy: "QuoteShipping/GetCarrierQuote"}
	if q != want {
		t.Fatalf("got %+v, want %+v", q, want)
	}
}

func TestQuoteShippingRejectsBadInput(t *testing.T) {
	for _, c := range []struct {
		postalCode string
		weightKg   float64
	}{{"", 1}, {"10115", 0}, {"10115", -1}, {"10115", 1e308}, {"10115", math.NaN()}} {
		if _, err := QuoteShipping(fakeContext{}, context.Background(), c.postalCode, c.weightKg); err == nil {
			t.Errorf("%q, %v: want an error", c.postalCode, c.weightKg)
		}
	}
}

func TestQuoteShippingTimesOut(t *testing.T) {
	_, err := QuoteShipping(fakeContext{}, context.Background(), "99501", 1)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want a deadline error", err)
	}
}

func TestQuoteShippingStopsWhenFlowContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := QuoteShipping(fakeContext{}, ctx, "99501", 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want a canceled error", err)
	}
}

func TestQuoteShippingTagsTheSpan(t *testing.T) {
	span := &fakeSpan{tags: map[string]interface{}{}}
	q, err := QuoteShipping(fakeContext{tc: span}, context.Background(), "10115", 2.5)
	if err != nil {
		t.Fatal(err)
	}
	if q.TraceID != "trace-1" {
		t.Errorf("traceId: got %q, want trace-1", q.TraceID)
	}
	want := map[string]interface{}{"shipping.postal_code": "10115", "shipping.weight_kg": 2.5,
		"http.status_code": 200, "shipping.carrier": "MetroParcel"}
	for k, v := range want {
		if span.tags[k] != v {
			t.Errorf("tag %s: got %v, want %v", k, span.tags[k], v)
		}
	}
}

func TestQuoteShippingTagsTheFailure(t *testing.T) {
	span := &fakeSpan{tags: map[string]interface{}{}}
	if _, err := QuoteShipping(fakeContext{tc: span}, context.Background(), "99501", 1); err == nil {
		t.Fatal("want an error")
	}
	if span.tags["shipping.lookup_error"] != "context deadline exceeded" {
		t.Fatalf("got tags %v", span.tags)
	}
}

func TestQuoteShippingInjectsTheTraceHeaders(t *testing.T) {
	tracer.injected = nil
	span := &fakeSpan{tags: map[string]interface{}{}}
	if _, err := QuoteShipping(fakeContext{tc: span}, context.Background(), "10115", 2.5); err != nil {
		t.Fatal(err)
	}
	if len(tracer.injected) != 1 || tracer.injected[0] != "00-trace-1-span-1-01" {
		t.Fatalf("got injected %v", tracer.injected)
	}
}

func TestQuoteShippingWithoutTracing(t *testing.T) {
	tracer.injected = nil
	q, err := QuoteShipping(fakeContext{}, context.Background(), "10115", 2.5)
	if err != nil || q.TraceID != "" || len(tracer.injected) != 0 {
		t.Fatalf("got %+v, %v, injected %v", q, err, tracer.injected)
	}
}
