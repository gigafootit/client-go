// patch to add guard for zero/negative qps
func NewTokenBucketRateLimiter(qps, burst float64) *TokenBucketRateLimiter {
    if qps <= 0 {
        return &TokenBucketRateLimiter{qps: 0, burst: 0}
    }
    // existing logic
    return &TokenBucketRateLimiter{qps: qps, burst: burst}
}
