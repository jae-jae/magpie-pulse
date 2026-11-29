package model

import (
	"math"
	"testing"
	"time"
)

func TestSegmentCount(t *testing.T) {
	cases := []struct {
		name string
		span time.Duration
		want int
	}{
		{name: "zero", span: 0, want: 10},
		{name: "negative", span: -time.Hour, want: 10},
		{name: "1h", span: time.Hour, want: 1},
		{name: "5h", span: 5 * time.Hour, want: 5},
		{name: "12h", span: 12 * time.Hour, want: 12},
		{name: "24h", span: 24 * time.Hour, want: 12},
		{name: "2d", span: 48 * time.Hour, want: 2},
		{name: "7d", span: 7 * 24 * time.Hour, want: 7},
		{name: "14d", span: 14 * 24 * time.Hour, want: 7},
		{name: "30d", span: 30 * 24 * time.Hour, want: 10},
		{name: "30m_rounds_to_min_1", span: 30 * time.Minute, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SegmentCount(tc.span); got != tc.want {
				t.Fatalf("SegmentCount(%v) = %d, want %d", tc.span, got, tc.want)
			}
		})
	}
}

func TestElapsedFraction(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		win     QuotaWindow
		want    float64
		wantOK  bool
		epsilon float64
	}{
		{
			name:   "unknown span",
			win:    QuotaWindow{Name: "Gemini", ResetsAt: now.Add(time.Hour).Format(time.RFC3339)},
			wantOK: false,
		},
		{
			name:   "missing reset info",
			win:    QuotaWindow{Name: "5 hours"},
			wantOK: false,
		},
		{
			name:    "resetsAt 5h window 1h left",
			win:     QuotaWindow{Name: "5 hours", ResetsAt: now.Add(time.Hour).Format(time.RFC3339)},
			want:    0.8,
			wantOK:  true,
			epsilon: 1e-6,
		},
		{
			name:    "resetSecs only",
			win:     QuotaWindow{Name: "5 hours", ResetSecs: 3 * 3600},
			want:    0.4,
			wantOK:  true,
			epsilon: 1e-6,
		},
		{
			name:    "clamp past reset to 1",
			win:     QuotaWindow{Name: "5 hours", ResetsAt: now.Add(-10 * time.Minute).Format(time.RFC3339)},
			want:    1.0,
			wantOK:  true,
			epsilon: 1e-6,
		},
		{
			name:    "clamp before window start to 0",
			win:     QuotaWindow{Name: "5 hours", ResetsAt: now.Add(6 * time.Hour).Format(time.RFC3339)},
			want:    0.0,
			wantOK:  true,
			epsilon: 1e-6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.win.ElapsedFraction(now)
			if ok != tc.wantOK {
				t.Fatalf("ElapsedFraction() ok = %v, want %v", ok, tc.wantOK)
			}
			if ok && math.Abs(got-tc.want) > tc.epsilon {
				t.Fatalf("ElapsedFraction() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluatePace(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name         string
		win          QuotaWindow
		wantState    PaceState
		wantDiffPct  float64
		wantSegments int
		wantSegAhead float64
		wantRunOut   time.Duration
		runOutTol    time.Duration
	}{
		{
			name: "5h window 1h left used 60 -> PaceUnder",
			win: QuotaWindow{
				Name:     "5 hours",
				Used:     60,
				ResetsAt: now.Add(time.Hour).Format(time.RFC3339),
			},
			wantState:    PaceUnder,
			wantDiffPct:  20,
			wantSegments: 5,
			wantSegAhead: 1.0,
		},
		{
			name: "5h window 3h left used 58 -> PaceOver",
			win: QuotaWindow{
				Name:     "5 hours",
				Used:     58,
				ResetsAt: now.Add(3 * time.Hour).Format(time.RFC3339),
			},
			wantState:    PaceOver,
			wantDiffPct:  -18,
			wantSegments: 5,
			wantSegAhead: 0.9,
			wantRunOut:   86*time.Minute + 53*time.Second,
			runOutTol:    time.Second,
		},
		{
			name: "used 78 elapsed 0.8 -> PaceOnTrack",
			win: QuotaWindow{
				Name:     "5 hours",
				Used:     78,
				ResetsAt: now.Add(time.Hour).Format(time.RFC3339),
			},
			wantState:    PaceOnTrack,
			wantDiffPct:  2,
			wantSegments: 5,
			wantSegAhead: 0.1,
		},
		{
			name: "spent -> PaceNone",
			win: QuotaWindow{
				Name:     "5 hours",
				Used:     100,
				ResetsAt: now.Add(time.Hour).Format(time.RFC3339),
			},
			wantState: PaceNone,
		},
		{
			name: "unknown span -> PaceNone",
			win: QuotaWindow{
				Name:     "Gemini",
				Used:     40,
				ResetsAt: now.Add(time.Hour).Format(time.RFC3339),
			},
			wantState: PaceNone,
		},
		{
			name: "too early (< 2% elapsed) -> PaceNone",
			win: QuotaWindow{
				Name:     "5 hours",
				Used:     10,
				ResetsAt: now.Add(4*time.Hour + 57*time.Minute).Format(time.RFC3339),
			},
			wantState: PaceNone,
		},
		{
			name: "ResetSecs-only window works",
			win: QuotaWindow{
				Name:      "5 hours",
				Used:      20,
				ResetSecs: 3600,
			},
			wantState:    PaceUnder,
			wantDiffPct:  60,
			wantSegments: 5,
			wantSegAhead: 3.0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.win.EvaluatePace(now)
			if got.State != tc.wantState {
				t.Fatalf("State = %v, want %v (full: %+v)", got.State, tc.wantState, got)
			}
			if tc.wantState == PaceNone {
				return
			}
			if got.Segments != tc.wantSegments {
				t.Fatalf("Segments = %d, want %d", got.Segments, tc.wantSegments)
			}
			if math.Abs(got.DiffPct-tc.wantDiffPct) > 1e-6 {
				t.Fatalf("DiffPct = %v, want %v", got.DiffPct, tc.wantDiffPct)
			}
			if math.Abs(got.SegmentsAhead-tc.wantSegAhead) > 1e-6 {
				t.Fatalf("SegmentsAhead = %v, want %v", got.SegmentsAhead, tc.wantSegAhead)
			}
			if tc.wantState == PaceOver {
				diff := got.RunOut - tc.wantRunOut
				if diff < 0 {
					diff = -diff
				}
				if diff > tc.runOutTol {
					t.Fatalf("RunOut = %v, want %v (+/- %v)", got.RunOut, tc.wantRunOut, tc.runOutTol)
				}
			}
		})
	}
}

func TestFormatCompactDurationLocale(t *testing.T) {
	cases := []struct {
		locale string
		d      time.Duration
		want   string
	}{
		{"en", 27 * time.Hour, "1d 3h"},
		{"en", 48 * time.Hour, "2d"},
		{"en", 2*time.Hour + 10*time.Minute, "2h 10m"},
		{"en", 3 * time.Hour, "3h"},
		{"en", 40 * time.Minute, "40m"},
		{"en", 15 * time.Second, "1m"},
		{"en", 0, "1m"},
		{"zh-Hans", 27 * time.Hour, "1 天 3 小时"},
		{"zh-Hans", 48 * time.Hour, "2 天"},
		{"zh-Hans", 2*time.Hour + 10*time.Minute, "2 小时 10 分"},
		{"zh-Hans", 3 * time.Hour, "3 小时"},
		{"zh-Hans", 40 * time.Minute, "40 分钟"},
		{"zh-Hans", 15 * time.Second, "1 分钟"},
		{"zh-Hans", 0, "1 分钟"},
	}

	for _, tc := range cases {
		if got := FormatCompactDurationLocale(tc.locale, tc.d); got != tc.want {
			t.Errorf("FormatCompactDurationLocale(%q, %v) = %q, want %q", tc.locale, tc.d, got, tc.want)
		}
	}
}
