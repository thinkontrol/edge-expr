package edgeexpr

import (
	"testing"
	"time"
)

func TestGetPointsKeepsLatestPushSnapshotWhenCacheUpdatesInPlace(t *testing.T) {
	publishCycle := time.Duration(0)
	v := &Variable{Cache: NewCache(nil), PublishCycle: &publishCycle}
	timestamp := time.Now()
	v.Cache.AddPoint(&Point{Value: 1.0, Timestamp: timestamp})

	points := v.GetPoints(1, 0)
	if len(points) != 1 {
		t.Fatalf("GetPoints() returned %d points; want 1", len(points))
	}
	if v.LatestPush == nil {
		t.Fatal("LatestPush is nil after a push")
	}

	// AddPoint updates the existing point in place when the timestamp matches.
	v.Cache.AddPoint(&Point{Value: 2.0, Timestamp: timestamp})
	if got := v.Cache.Points[0].Value; got != 2.0 {
		t.Fatalf("cache value = %v; want 2", got)
	}

	if got := v.LatestPush.Value; got != 1.0 {
		t.Fatalf("LatestPush.Value = %v; want the pushed snapshot 1", got)
	}
	if got := points[0].Value; got != 1.0 {
		t.Fatalf("pushed point value = %v; want the pushed snapshot 1", got)
	}
	if !v.ChangedWithLatestPushValue() {
		t.Fatal("ChangedWithLatestPushValue() = false; want true after cache value changed")
	}
}

func TestChangedWithLatestPushValueComparesByteSlices(t *testing.T) {
	publishCycle := time.Duration(0)
	v := &Variable{Cache: NewCache(nil), PublishCycle: &publishCycle}
	timestamp := time.Now()
	v.Cache.AddPoint(&Point{Value: []byte{1, 2, 3}, Timestamp: timestamp})
	if points := v.GetPoints(1, 0); len(points) != 1 {
		t.Fatalf("GetPoints() returned %d points; want 1", len(points))
	}

	v.Cache.AddPoint(&Point{Value: []byte{1, 2, 3}, Timestamp: timestamp})
	if v.ChangedWithLatestPushValue() {
		t.Fatal("ChangedWithLatestPushValue() = true; want false for identical byte slices")
	}

	v.Cache.AddPoint(&Point{Value: []byte{1, 2, 4}, Timestamp: timestamp})
	if !v.ChangedWithLatestPushValue() {
		t.Fatal("ChangedWithLatestPushValue() = false; want true for different byte slices")
	}
}

func TestLatestPushSurvivesCacheExpiry(t *testing.T) {
	publishCycle := time.Duration(0)
	expireDuration := time.Nanosecond
	v := &Variable{Cache: NewCache(&expireDuration), PublishCycle: &publishCycle}
	firstTimestamp := time.Now().Add(-time.Hour)
	v.Cache.AddPoint(&Point{Value: 1.0, Timestamp: firstTimestamp})
	if points := v.GetPoints(1, 0); len(points) != 1 {
		t.Fatalf("GetPoints() returned %d points; want 1", len(points))
	}

	v.Cache.AddPoint(&Point{Value: 2.0, Timestamp: time.Now()})

	if v.LatestPush == nil {
		t.Fatal("LatestPush is nil after the cache dropped the pushed point")
	}
	if got := v.LatestPush.Value; got != 1.0 {
		t.Fatalf("LatestPush.Value = %v; want the pushed snapshot 1", got)
	}
	if !v.LatestPush.Timestamp.Equal(firstTimestamp) {
		t.Fatalf("LatestPush.Timestamp = %v; want %v", v.LatestPush.Timestamp, firstTimestamp)
	}
}

func TestPointCloneDeepCopiesMutableFields(t *testing.T) {
	statusCode := uint32(1)
	value := []byte{1, 2, 3}
	point := &Point{Value: value, StatusCode: &statusCode}

	cloned := point.Clone()
	value[0] = 9
	statusCode = 2

	if got := cloned.Value.([]byte)[0]; got != 1 {
		t.Fatalf("cloned byte slice was mutated: got %d; want 1", got)
	}
	if cloned.StatusCode == nil || *cloned.StatusCode != 1 {
		t.Fatalf("cloned StatusCode = %v; want 1", cloned.StatusCode)
	}
}
