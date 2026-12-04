package edgeexpr

import (
	"sync"
	"testing"
	"time"
)

func TestAddPointStoresImmutableSnapshot(t *testing.T) {
	cache := NewCache(nil)
	timestamp := time.Now()
	statusCode := uint32(1)
	value := []byte{1, 2, 3}
	point := &Point{Value: value, Timestamp: timestamp, StatusCode: &statusCode}

	cache.AddPoint(point)
	value[0] = 9
	statusCode = 2

	if cache.Points[0] == point {
		t.Fatal("cache stored the caller's point instead of a snapshot")
	}
	if got := cache.Points[0].Value.([]byte)[0]; got != 1 {
		t.Fatalf("stored value changed through the caller's slice: got %d; want 1", got)
	}
	if cache.Points[0].StatusCode == nil || *cache.Points[0].StatusCode != 1 {
		t.Fatalf("stored StatusCode changed through the caller's pointer: got %v; want 1", cache.Points[0].StatusCode)
	}
}

func TestValueReturnsMutableSnapshot(t *testing.T) {
	cache := NewCache(nil)
	cache.AddPoint(&Point{Value: []byte{1, 2, 3}, Timestamp: time.Now()})

	value := cache.Value().([]byte)
	value[0] = 9

	if got := cache.Points[0].Value.([]byte)[0]; got != 1 {
		t.Fatalf("mutating Value() changed the cache: got %d; want 1", got)
	}
}

func TestWindowPointsRemainStableAfterSameTimestampUpdate(t *testing.T) {
	cache := NewCache(nil)
	timestamp := time.Now()
	cache.AddPoint(&Point{Value: 1.0, Timestamp: timestamp})

	points := cache.getPointsInWindow("1h")
	if len(points) != 1 {
		t.Fatalf("getPointsInWindow() returned %d points; want 1", len(points))
	}

	cache.AddPoint(&Point{Value: 2.0, Timestamp: timestamp})

	if got := points[0].Value; got != 1.0 {
		t.Fatalf("window snapshot changed after AddPoint: got %v; want 1", got)
	}
	if got := cache.Points[0].Value; got != 2.0 {
		t.Fatalf("cache value = %v; want 2", got)
	}
}

func TestNonPositiveExpiryFallsBackToDefault(t *testing.T) {
	zero := time.Duration(0)
	cache := NewCache(&zero)
	if cache.ExpireDuration != DefaultCacheDuration {
		t.Fatalf("ExpireDuration = %v; want %v", cache.ExpireDuration, DefaultCacheDuration)
	}

	cache.ExpireDuration = 0
	cache.AddPoint(&Point{Value: 1.0, Timestamp: time.Now().Add(-time.Hour)})
	cache.AddPoint(&Point{Value: 2.0, Timestamp: time.Now()})
	if got := cache.Len(); got != 1 {
		t.Fatalf("Len() = %d; want 1 after expiry cleanup", got)
	}
}

func TestLambdaNonBoolReturnsErrorInsteadOfPanicking(t *testing.T) {
	expire := 2 * time.Hour
	cache := NewCache(&expire)
	cache.AddPoint(&Point{Value: 1.0, Timestamp: time.Now().Add(-time.Hour)})
	cache.AddPoint(&Point{Value: 2.0, Timestamp: time.Now()})

	if _, err := cache.EveryBy("x => x", "1s"); err == nil {
		t.Fatal("EveryBy() with a non-bool lambda result returned nil error")
	}
}

func TestConcurrentWindowReadsAndAddPoint(t *testing.T) {
	expire := time.Millisecond
	cache := NewCache(&expire)
	timestamp := time.Now()
	cache.AddPoint(&Point{Value: 1.0, Timestamp: timestamp})

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			_, _ = cache.MA("1h")
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			_, _ = cache.EveryBy("x => true", "1h")
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			cache.AddPoint(&Point{Value: float64(i), Timestamp: time.Now()})
		}
	}()
	wg.Wait()
}
