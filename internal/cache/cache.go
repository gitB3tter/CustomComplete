package cache

import (
	"fmt"
	"time"
)

type Control string

func (c Control) String() string {
	return string(c)
}

const (
	NoCache   Control = "no-cache"
	NoStore   Control = "no-store, max-age=0"
	Immutable Control = "public, max-age=31536000, immutable"
)

func Public(maxAge, staleWhileRevalidate time.Duration) Control {
	ageSeconds := int(maxAge.Seconds())
	if staleWhileRevalidate > 0 {
		return Control(fmt.Sprintf("public, max-age=%d, stale-while-revalidate=%d", ageSeconds, int(staleWhileRevalidate.Seconds())))
	}
	return Control(fmt.Sprintf("public, max-age=%d", ageSeconds))
}
