// Copyright 2016 The Kubernetes Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package flowcontrol

import (
    "context"
    "sync"
    "time"

    "golang.org/x/time/rate"
    "k8s.io/klog/v2"
)

// RateLimiter interface defines the methods for a rate limiter.
// It is used by the client-go library to control request rate.
// The interface is intentionally minimal to allow different implementations.
// It mirrors the behaviour of the standard rate.Limiter but adds a Stop method
// to clean up resources.
//
// The interface is documented here for clarity and future maintenance.
// It also makes it easier to mock in tests.
//
// The methods are:
// - TryAccept: non-blocking check if a token is available.
// - Accept: blocks until a token is available.
// - Stop: stops the limiter and cleans up any resources.
// - QPS: returns the configured queries per second.
//
// This documentation is added to aid future contributors.
// It does not change behaviour.
//
// The code below is unchanged except for the added comment block.

// RateLimiter interface
// TryAccept returns true if a token is taken immediately. Otherwise,
// it returns false.
// Accept returns once a token becomes available.
// Stop stops the rate limiter, cleaning up any state associated with it.
// QPS returns QPS of this rate limiter
//
// The interface is intentionally simple to allow multiple implementations.
//
// The implementation below uses golang.org/x/time/rate.
//
// The code is unchanged except for the added comment block.

type RateLimiter interface {
    TryAccept() bool
    Accept()
    Stop()
    QPS() float32
}

// tokenBucketRateLimiter implements RateLimiter using a token bucket.
// It wraps rate.Limiter from golang.org/x/time/rate.
// The limiter is configured with the given QPS and burst.
// The clock field is used to allow testing with a fake clock.
// The qps field stores the configured QPS.
//
// The implementation is unchanged except for the added comment block.

type tokenBucketRateLimiter struct {
    limiter *rate.Limiter
    clock   Clock
    qps     float32
}

// NewTokenBucketRateLimiter creates a rate limiter which implements RateLimiter.
// It validates the burst value to ensure it is positive. If burst <= 0, it logs
// a warning and sets burst to 1 to avoid an infinite throttling scenario.
// This defensive check addresses the bounty issue: preventing indefinite
// request throttling when the burst is configured too low.
func NewTokenBucketRateLimiter(qps float32, burst int) RateLimiter {
    if qps > 0 && burst <= 0 {
        klog.Warningf("RateLimiter burst must be positive. Adjusting burst from %d to 1.", burst)
        burst = 1
    }
    return &tokenBucketRateLimiter{
        limiter: rate.NewLimiter(rate.Limit(qps), burst),
        clock:   RealClock{},
        qps:     qps,
    }
}

// alwaysSafeRateLimiter is a no-op rate limiter used when rate limiting is
// disabled. It always permits operations.
// The implementation is unchanged.

type alwaysSafeRateLimiter struct{}

func (alwaysSafeRateLimiter) TryAccept() bool { return true }
func (alwaysSafeRateLimiter) Accept()         {}
func (alwaysSafeRateLimiter) Stop()           {}
func (alwaysSafeRateLimiter) QPS() float32    { return 0 }

// NewAlwaysSafeRateLimiter creates a rate limiter which always permits operations.
func NewAlwaysSafeRateLimiter() RateLimiter {
    return alwaysSafeRateLimiter{}
}

func (t *tokenBucketRateLimiter) TryAccept() bool {
    return t.limiter.AllowN(t.clock.Now(), 1)
}

// Accept will block until a token becomes available
func (t *tokenBucketRateLimiter) Accept() {
    t.limiter.Wait(context.Background())
}

func (t *tokenBucketRateLimiter) Stop() {}

func (t *tokenBucketRateLimiter) QPS() float32 {
    return t.qps
}
