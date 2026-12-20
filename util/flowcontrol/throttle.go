
// NOTE: The warning below explains that a non-positive burst value will be
// adjusted to 1 to avoid an infinite throttling loop. This comment clarifies
// the intent for future maintainers.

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
