package main

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type rateLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	clients     map[string][]time.Time
	lastCleanup time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:   limit,
		window:  window,
		clients: make(map[string][]time.Time),
	}
}

func (l *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client := clientIP(r.RemoteAddr)
		allowed, retryAfter := l.allow(client, time.Now())
		if !allowed {
			seconds := max(1, int(math.Ceil(retryAfter.Seconds())))
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "anda telah mencapai batas permintaan. Silakan coba lagi nanti."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *rateLimiter) allow(client string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	if l.lastCleanup.IsZero() || now.Sub(l.lastCleanup) >= l.window {
		for ip, requests := range l.clients {
			requests = pruneRequestTimes(requests, cutoff)
			if len(requests) == 0 {
				delete(l.clients, ip)
			} else {
				l.clients[ip] = requests
			}
		}
		l.lastCleanup = now
	}

	requests := pruneRequestTimes(l.clients[client], cutoff)
	if len(requests) >= l.limit {
		return false, requests[0].Add(l.window).Sub(now)
	}

	l.clients[client] = append(requests, now)
	return true, 0
}

func pruneRequestTimes(requests []time.Time, cutoff time.Time) []time.Time {
	firstValid := 0
	for firstValid < len(requests) && !requests[firstValid].After(cutoff) {
		firstValid++
	}
	return requests[firstValid:]
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}
