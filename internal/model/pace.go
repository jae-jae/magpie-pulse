package model

import (
	"fmt"
	"math"
	"time"
)

// PaceState classifies quota consumption rate relative to elapsed window time.
type PaceState int

const (
	PaceNone PaceState = iota
	PaceOnTrack
	PaceUnder
	PaceOver
)

// Pace summarizes how quota usage compares against elapsed cycle time.
type Pace struct {
	State         PaceState
	Elapsed       float64       // 0..1 fraction of window time elapsed
	DiffPct       float64       // (elapsed - used) * 100, percentage points of total quota; >0 = under-using
	Segments      int           // SegmentCount(span)
	SegmentsAhead float64       // |DiffPct| / (100/Segments)
	RunOut        time.Duration // only for PaceOver: projected time from now until quota is exhausted at current rate
}

// SegmentCount chooses a time-based segment count (at most 12) for a window span.
func SegmentCount(span time.Duration) int {
	if span <= 0 {
		return 10
	}
	unit := 24 * time.Hour
	if span <= 24*time.Hour {
		unit = time.Hour
	}
	n := int(math.Round(float64(span) / float64(unit)))
	if n < 1 {
		n = 1
	}
	if n <= 12 {
		return n
	}
	per := (n + 11) / 12
	return (n + per - 1) / per
}

// ElapsedFraction returns 0..1 progress through the current reset window using
// ResetsAt or ResetSecs when the window span is known.
func (w QuotaWindow) ElapsedFraction(now time.Time) (float64, bool) {
	span := w.InferSpanDuration()
	if span <= 0 {
		return 0, false
	}
	resetAt, ok := w.ResetTime()
	if !ok {
		if w.ResetSecs <= 0 {
			return 0, false
		}
		resetAt = now.Add(time.Duration(w.ResetSecs) * time.Second)
	}
	rem := resetAt.Sub(now)
	elapsed := 1.0 - float64(rem)/float64(span)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > 1 {
		elapsed = 1
	}
	return elapsed, true
}

// EvaluatePace compares current quota consumption against elapsed window time.
func (w QuotaWindow) EvaluatePace(now time.Time) Pace {
	used := w.UsedFraction()
	if w.IsText || w.IsSpent() || used >= 1 {
		return Pace{State: PaceNone}
	}
	elapsed, ok := w.ElapsedFraction(now)
	if !ok || elapsed < 0.02 {
		return Pace{State: PaceNone}
	}
	span := w.InferSpanDuration()
	segs := SegmentCount(span)
	diff := (elapsed - used) * 100.0
	segsAhead := math.Abs(diff) / (100.0 / float64(segs))

	p := Pace{
		Elapsed:       elapsed,
		DiffPct:       diff,
		Segments:      segs,
		SegmentsAhead: segsAhead,
	}
	switch {
	case math.Abs(diff) <= 5:
		p.State = PaceOnTrack
	case diff > 5:
		p.State = PaceUnder
	default:
		p.State = PaceOver
		elapsedDur := elapsed * float64(span)
		rate := used / elapsedDur
		if rate > 0 {
			p.RunOut = time.Duration((1.0 - used) / rate)
		}
	}
	return p
}

// FormatCompactDurationLocale formats a duration concisely for pace hints.
func FormatCompactDurationLocale(locale string, d time.Duration) string {
	if d < 0 {
		d = 0
	}
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if isZhLocale(locale) {
		switch {
		case days >= 1:
			if hours > 0 {
				return fmt.Sprintf("%d 天 %d 小时", days, hours)
			}
			return fmt.Sprintf("%d 天", days)
		case hours >= 1:
			if mins > 0 {
				return fmt.Sprintf("%d 小时 %d 分", hours, mins)
			}
			return fmt.Sprintf("%d 小时", hours)
		default:
			return fmt.Sprintf("%d 分钟", max(mins, 1))
		}
	}
	switch {
	case days >= 1:
		if hours > 0 {
			return fmt.Sprintf("%dd %dh", days, hours)
		}
		return fmt.Sprintf("%dd", days)
	case hours >= 1:
		if mins > 0 {
			return fmt.Sprintf("%dh %dm", hours, mins)
		}
		return fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%dm", max(mins, 1))
	}
}
