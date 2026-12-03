package meta

import (
	"fmt"
	"time"
)

type CacheControl string

func (c CacheControl) String() string {
	return string(c)
}

const (
	CacheNoCache   CacheControl = "no-cache"
	CacheNoStore   CacheControl = "no-store, max-age=0"
	CacheImmutable CacheControl = "public, max-age=31536000, immutable"
)

func CachePublic(maxAge, staleWhileRevalidate time.Duration) CacheControl {
	ageSeconds := int(maxAge.Seconds())
	if staleWhileRevalidate > 0 {
		return CacheControl(fmt.Sprintf("public, max-age=%d, stale-while-revalidate=%d", ageSeconds, int(staleWhileRevalidate.Seconds())))
	}
	return CacheControl(fmt.Sprintf("public, max-age=%d", ageSeconds))
}
