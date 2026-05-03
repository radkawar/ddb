package expr

import (
	"fmt"
	"reflect"
	"sync"
)

// fieldCache provides thread-safe caching for field reflection results
// Optimized for AWS Lambda where containers are reused across invocations
type fieldCache struct {
	mu      sync.RWMutex
	cache   map[string]FieldInfo
	maxSize int
}

// 1000 is a reasonable limit for Lambda
var globalFieldCache = &fieldCache{
	cache:   make(map[string]FieldInfo),
	maxSize: 1000,
}

func (fc *fieldCache) get(cacheKey string) (FieldInfo, bool) {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	info, exists := fc.cache[cacheKey]
	return info, exists
}

func (fc *fieldCache) set(cacheKey string, info FieldInfo) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	// Simple approach: if we hit the limit, clear everything
	if len(fc.cache) >= fc.maxSize {
		fc.cache = make(map[string]FieldInfo)
	}

	fc.cache[cacheKey] = info
}

// buildCacheKey creates a cache key from type and field path
func buildCacheKey(itemType reflect.Type, fieldPath string) string {
	return fmt.Sprintf("%s.%s", itemType.String(), fieldPath)
}
