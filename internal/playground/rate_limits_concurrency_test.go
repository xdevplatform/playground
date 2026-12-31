package playground

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Concurrent requests to an endpoint with its own limit must share one counter.
// GET /2/users/me allows 75 requests per window, so 75 of 200 get through.
func TestEndpointRateLimitConcurrentRequests(t *testing.T) {
	for name, state := range map[string]*State{"with state": NewStateWithConfig(&PlaygroundConfig{}), "without state": nil} {
		t.Run(name, func(t *testing.T) {
			handler := createUnifiedOpenAPIHandler(&OpenAPISpec{}, state, NewExampleStore(), nil)

			var limited int64
			var wg sync.WaitGroup
			start := make(chan struct{})
			for i := 0; i < 200; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					req := httptest.NewRequest(http.MethodGet, "/2/users/me", nil)
					req.Header.Set("Authorization", "Bearer test")
					rec := httptest.NewRecorder()
					handler(rec, req)
					if rec.Code == http.StatusTooManyRequests {
						atomic.AddInt64(&limited, 1)
					}
				}()
			}
			close(start)
			wg.Wait()

			assert.Equal(t, int64(125), limited)
		})
	}
}
