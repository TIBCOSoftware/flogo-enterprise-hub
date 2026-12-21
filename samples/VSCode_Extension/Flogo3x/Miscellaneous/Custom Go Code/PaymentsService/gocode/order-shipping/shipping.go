// Package ordershipping quotes the shipping of an order. It shows how Go code uses the two contexts the Go Code
// activity passes in: activity.Context for the activity's logger, names and tracing, context.Context for a deadline.
package ordershipping

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/project-flogo/core/activity"
	"github.com/project-flogo/core/support/trace"
)

// carrierURL is the carrier's rate service; askCarrier stands in for it, so the sample needs no network.
const carrierURL = "https://rates.carrier.example.com/v1/quote"

// carrierTimeout is how long QuoteShipping waits for the carrier's rate service.
const carrierTimeout = 2 * time.Second

// maxWeightKg is the heaviest parcel the carrier takes.
const maxWeightKg = 1000

// Quote is a shipping quote for one order.
type Quote struct {
	Carrier      string  `json:"carrier"`
	Cost         float64 `json:"cost"`
	DeliveryDays int     `json:"deliveryDays"`
	QuotedBy     string  `json:"quotedBy"`
	TraceID      string  `json:"traceId,omitempty"`
}

// QuoteShipping quotes the shipping of a parcel of weightKg to postalCode.
//
// Rules for a function that takes the contexts of the Go Code activity:
//   - activity.Context (github.com/project-flogo/core/activity) and context.Context are optional: take at most one
//     of each, in any position and with any name. Go's convention puts them first, as here.
//   - The activity passes both in, so they are not input fields. The other parameters are the input fields, named
//     as written (postalCode, weightKg); the last result, an error, is the output field "error".
//   - Take them as parameters of exactly these types: not as a pointer, a struct field or a result.
//   - Use neither after the function returns, for example in a goroutine that it started.
//   - ctx.GetTracingContext() is nil when the app runs without tracing: check it before each use.
func QuoteShipping(ctx activity.Context, goCtx context.Context, postalCode string, weightKg float64) (Quote, error) {
	logger := ctx.Logger()
	quotedBy := ctx.ActivityHost().Name() + "/" + ctx.Name()

	// Custom tags on the activity's span. With tracing on, the engine also starts each log line with the trace and
	// span IDs, so the function does not log them itself.
	if ctx.GetTracingContext() != nil {
		ctx.GetTracingContext().SetTag("shipping.postal_code", postalCode)
		ctx.GetTracingContext().SetTag("shipping.weight_kg", weightKg)
	}

	postalCode = strings.TrimSpace(postalCode)
	if postalCode == "" || math.IsNaN(weightKg) || weightKg <= 0 || weightKg > maxWeightKg {
		logger.Warnf("[%s] Rejected postal code %q, %g kg", quotedBy, postalCode, weightKg)
		return Quote{}, fmt.Errorf("a postal code and a weight above 0 and up to %d kg are required", maxWeightKg)
	}

	// The flow's context ends when the request ends; the deadline also stops a slow carrier.
	lookupCtx, cancel := context.WithTimeout(goCtx, carrierTimeout)
	defer cancel()
	query := url.Values{"postalCode": {postalCode}, "weightKg": {strconv.FormatFloat(weightKg, 'f', -1, 64)}}
	req, err := http.NewRequestWithContext(lookupCtx, http.MethodGet, carrierURL+"?"+query.Encode(), nil)
	if err != nil {
		return Quote{}, fmt.Errorf("carrier request: %w", err)
	}

	// The trace headers (traceparent) let the carrier's service join this trace.
	if ctx.GetTracingContext() != nil {
		_ = trace.GetTracer().Inject(ctx.GetTracingContext(), trace.HTTPHeaders, req)
		logger.Debugf("[%s] Carrier request traceparent %s", quotedBy, req.Header.Get("traceparent"))
	}

	resp, err := askCarrier(req, weightKg)
	if err != nil {
		logger.Errorf("[%s] Postal code %s, %.2f kg: carrier lookup failed: %v", quotedBy, postalCode, weightKg, err)
		if ctx.GetTracingContext() != nil {
			ctx.GetTracingContext().SetTag("shipping.lookup_error", err.Error())
		}
		return Quote{}, fmt.Errorf("carrier lookup failed: %w", err)
	}

	// More custom tags: the carrier's answer.
	if ctx.GetTracingContext() != nil {
		ctx.GetTracingContext().SetTag("http.status_code", resp.StatusCode)
		ctx.GetTracingContext().SetTag("shipping.carrier", resp.Quote.Carrier)
	}

	q := resp.Quote
	q.QuotedBy = quotedBy
	// A caller can quote the trace ID to find the request in the tracing backend.
	if ctx.GetTracingContext() != nil {
		q.TraceID = ctx.GetTracingContext().TraceID()
	}
	logger.Infof("[%s] Postal code %s, %.2f kg: %s, %.2f, %d days", quotedBy, postalCode, weightKg,
		q.Carrier, q.Cost, q.DeliveryDays)
	return q, nil
}

// carrierResponse is what the carrier's rate service answers.
type carrierResponse struct {
	StatusCode int
	Quote      Quote
}

// askCarrier stands in for sending req to the carrier (http.DefaultClient.Do(req)). Postal codes starting with "99"
// are remote areas, whose carrier answers after 3 seconds, so the 2-second deadline ends the call.
func askCarrier(req *http.Request, weightKg float64) (carrierResponse, error) {
	latency, q := 100*time.Millisecond, Quote{Carrier: "MetroParcel", Cost: 4.99 + 1.20*weightKg, DeliveryDays: 2}
	if strings.HasPrefix(req.URL.Query().Get("postalCode"), "99") {
		latency, q = 3*time.Second, Quote{Carrier: "RemoteFreight", Cost: 14.99 + 2.50*weightKg, DeliveryDays: 7}
	}
	select {
	case <-time.After(latency):
		q.Cost = math.Round(q.Cost*100) / 100
		return carrierResponse{StatusCode: http.StatusOK, Quote: q}, nil
	case <-req.Context().Done():
		return carrierResponse{}, req.Context().Err()
	}
}
