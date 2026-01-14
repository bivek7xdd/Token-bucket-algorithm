package bucket

import (
	"sync"
	"time"
)

type Bucket struct {
	Capacity       float64 // max token allowd
	Rate           float64 // token added per second
	CurrentTokens  float64 // how many tokens right now
	LastRefillTime time.Time
	Mutex          sync.Mutex
}

func NewBucket(capacity float64, rate float64) *Bucket {
	return &Bucket{
		Capacity:       capacity,
		Rate:           rate,
		CurrentTokens:  capacity,
		LastRefillTime: time.Now(),
	}
}

func (b *Bucket) Allow() bool {
	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	now := time.Now()

	elipsed := now.Sub(b.LastRefillTime).Seconds()

	tokensToAdd := elipsed * b.Rate

	b.CurrentTokens += tokensToAdd

	if b.CurrentTokens > b.Capacity {
		b.CurrentTokens = b.Capacity
	}

	b.LastRefillTime = now

	if b.CurrentTokens >= 1 {
		b.CurrentTokens--
		return true
	}
	return false
}
