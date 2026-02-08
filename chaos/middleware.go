package chaos

import (
	"log"
	"math/rand"
	"net/http"
	"time"
)

type Middleware struct {
	config *Config
	random *rand.Rand
}

func NewMiddleware(config *Config) *Middleware {
	return &Middleware{
		config: config,
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (m *Middleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !m.config.IsEnabled() {
			next.ServeHTTP(w, r)
			return
		}

		if err := m.injectLatency(); err != nil {
			log.Printf("Request cancelled during latency injection: %v", err)
			http.Error(w, "Request timeout", http.StatusRequestTimeout)
			return
		}

		if m.shouldInjectError() {
			log.Printf("Injecting HTTP 500 error for: %s %s", r.Method, r.URL.Path)
			http.Error(w, "Chaos injected error", http.StatusInternalServerError)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (m *Middleware) injectLatency() error {
	min, max := m.config.GetLatencyRange()

	delayRange := max - min
	var delay time.Duration
	if delayRange > 0 {
		delay = min + time.Duration(m.random.Int63n(int64(delayRange)))
	} else {
		delay = min
	}

	if delay > 0 {
		log.Printf("[CHAOS] Injecting latency: %v", delay)
		time.Sleep(delay)
	}

	return nil
}

func (m *Middleware) shouldInjectError() bool {
	errorRate := m.config.GetErrorRate()
	if errorRate <= 0 {
		return false
	}

	return m.random.Float64() < errorRate
}
