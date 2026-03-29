package httpx

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type RetryPolicy struct { MaxAttempts int; InitialBackoff, MaxBackoff time.Duration }
var DefaultRetryPolicy = RetryPolicy{MaxAttempts: 3, InitialBackoff: 250 * time.Millisecond, MaxBackoff: 2 * time.Second}
func (p RetryPolicy) Do(ctx context.Context, attempt func(context.Context)(*http.Response,error)) (*http.Response,error) {
	if p.MaxAttempts <= 0 { p.MaxAttempts = DefaultRetryPolicy.MaxAttempts }
	if p.InitialBackoff <= 0 { p.InitialBackoff = DefaultRetryPolicy.InitialBackoff }
	if p.MaxBackoff <= 0 || p.MaxBackoff < p.InitialBackoff { p.MaxBackoff = DefaultRetryPolicy.MaxBackoff }
	var last error
	for i:=0;i<p.MaxAttempts;i++ {
		resp, err := attempt(ctx)
		if err == nil && !shouldRetryStatus(resp.StatusCode) { return resp, nil }
		if err != nil {
			last = err
			if !shouldRetryError(err) { return nil, err }
		} else {
			last = fmt.Errorf("retryable status %d", resp.StatusCode)
			if i == p.MaxAttempts-1 { return resp, nil }
			if resp.Body != nil { _ = resp.Body.Close() }
		}
		if i == p.MaxAttempts-1 { break }
		wait := backoff(p, i)
		if err == nil && resp != nil {
			if ra := retryAfter(resp.Header.Get("Retry-After")); ra > 0 { wait = ra }
		}
		t := time.NewTimer(wait)
		select { case <-ctx.Done(): t.Stop(); return nil, ctx.Err(); case <-t.C: }
	}
	if last == nil { last = fmt.Errorf("request failed after %d attempts", p.MaxAttempts) }
	return nil, last
}
func backoff(p RetryPolicy, attempt int) time.Duration { wait := p.InitialBackoff; for i:=0;i<attempt;i++ { wait *= 2; if wait >= p.MaxBackoff { return p.MaxBackoff } }; return wait }
func shouldRetryStatus(code int) bool { switch code { case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout: return true }; return code >= 500 }
func shouldRetryError(err error) bool { if ne, ok := err.(net.Error); ok { return ne.Timeout() || ne.Temporary() }; m:=strings.ToLower(err.Error()); return strings.Contains(m,"timeout") || strings.Contains(m,"tempor") || strings.Contains(m,"connection reset") || strings.Contains(m,"eof") }
func retryAfter(v string) time.Duration { if secs, err := strconv.Atoi(v); err == nil && secs >= 0 { return time.Duration(secs)*time.Second }; if t, err := http.ParseTime(v); err == nil { if d := time.Until(t); d > 0 { return d } }; return 0 }
