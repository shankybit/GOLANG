package main

import (
	"fmt"
	"time"
)

type RateLimiter struct {
	tokens     chan struct{}
	refillTime time.Duration
}

func NewRateLimiter(rateLimit int, refillTime time.Duration) *RateLimiter {
	r1 := &RateLimiter{
		tokens:     make(chan struct{}, rateLimit),
		refillTime: refillTime,
	}
	for range rateLimit {
		r1.tokens <- struct{}{}
	}
	go r1.startRefill()
	return r1
}

func (r1 *RateLimiter) startRefill() {
	ticker := time.NewTicker(r1.refillTime)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			select {
			case r1.tokens <- struct{}{}:
			default:
			}
		}
	}
}

func (r1 *RateLimiter) allow() bool {
	select {
	case <-r1.tokens:
		return true
	default:
		return false
	}
}
func main() {

	rateLimiter := NewRateLimiter(5, time.Second)
	for range 10 {
		if rateLimiter.allow() {
			fmt.Println("Request Allowed")
		} else {
			fmt.Println("Request denied")
		}
		time.Sleep(300 * time.Millisecond)
	}

}
