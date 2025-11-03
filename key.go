package slidingcounter

import "time"

type cycleKey interface {
	Key(offset int) string
}

type DayCycleKey struct {
}

func (d *DayCycleKey) Key(offset int) string {
	return time.Now().AddDate(0, 0, offset).Format("20060102")
}

type HourCycleKey struct {
}

func (h *HourCycleKey) Key(offset int) string {
	return time.Now().Add(time.Duration(offset) * time.Hour).Format("20060102")
}
