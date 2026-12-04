package edgeexpr

import (
	"math"
	"reflect"
	"time"

	"github.com/samber/lo"
)

func (v *Variable) GetPoints(gcd, i int64) []*Point {
	var pushValues []*Point
	if v.PublishCycle == nil {
		return pushValues
	}
	if v.Cache == nil {
		return pushValues
	}
	if gcd <= 0 {
		return pushValues
	}

	publishCycle := int64(*v.PublishCycle)
	times := publishCycle / gcd
	due := times > 0 && i%times == 0
	if publishCycle > 0 && !due {
		return pushValues
	}

	v.pushMu.Lock()
	defer v.pushMu.Unlock()

	// Take a snapshot so the payload and LatestPush cannot be changed later by
	// AddPoint or by the caller mutating the returned point.
	latestPoint := v.Cache.PointCopy()
	if latestPoint == nil {
		return pushValues
	}

	if publishCycle <= 0 && !v.changedWithLatestPushValue(latestPoint) {
		return pushValues
	}

	pushValues = append(pushValues, latestPoint)
	v.LatestPush = latestPoint.Clone()
	return pushValues
}

func (v *Variable) ChangedWithLatestPushValue() bool {
	if v.Cache == nil {
		return false
	}

	v.pushMu.Lock()
	defer v.pushMu.Unlock()

	return v.changedWithLatestPushValue(v.Cache.PointCopy())
}

// changedWithLatestPushValue compares a cache snapshot with the last pushed
// snapshot. latestPoint must not be shared with the cache.
func (v *Variable) changedWithLatestPushValue(latestPoint *Point) bool {
	if v.LatestPush == nil {
		return true
	}
	if latestPoint == nil {
		return false
	}

	var changed bool
	lastPushTime := v.LatestPush.Timestamp

	switch cache := latestPoint.Value.(type) {
	case bool, string:
		changed = cache != v.LatestPush.Value
	case []byte:
		changed = !reflect.DeepEqual(cache, v.LatestPush.Value)
	default:
		fv1, err := ConvertToFloat64(cache)
		fv2, err2 := ConvertToFloat64(v.LatestPush.Value)
		if err != nil || err2 != nil {
			changed = !reflect.DeepEqual(cache, v.LatestPush.Value)
		} else {
			if v.DiffThreshold != nil {
				changed = math.Abs(fv1-fv2) >= *v.DiffThreshold
				break
			}
			if v.PctThreshold != nil {
				percentageChange := lo.Ternary(fv2 == 0, lo.Ternary(fv1 == 0, 0, math.MaxFloat64), ((fv1-fv2)/fv2)*100)
				changed = math.Abs(percentageChange) >= *v.PctThreshold
				break
			}
			changed = fv1 != fv2
		}
	}

	if changed {
		return true
	}
	if v.PublishCycle != nil && *v.PublishCycle < 0 {
		return lastPushTime.IsZero() || time.Since(lastPushTime) > (*v.PublishCycle).Abs()
	}
	return false
}
