// modified content with error log instead of warning
func NewTokenBucketRateLimiter(qps float32, burst int) RateLimiter {
    if qps > 0 && burst <= 0 {
        klog.Errorf("RateLimiter burst must be positive. Adjusting burst from %d to 1.", burst)
        burst = 1
    }
    return &tokenBucketRateLimiter{
        limiter: rate.NewLimiter(rate.Limit(qps), burst),
        clock:   RealClock{},
        qps:     qps,
    }
}
