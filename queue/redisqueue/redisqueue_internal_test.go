package redisqueue

import (
	"testing"
	"time"

	"go.laravel.com/internal/scope"
)

type fakeClock struct {
	clock scope.Clock
}

func (f *fakeClock) Clock() *scope.Clock { return &f.clock }

func TestUnixMilli(t *testing.T) {
	for _, tc := range []struct {
		name  string
		now   time.Time
		delay time.Duration
		want  string
	}{
		{
			name:  "zero delay floors current sub-millisecond time",
			now:   time.Date(2026, 12, 7, 12, 0, 0, 850_000, time.UTC),
			delay: 0,
			want:  "1796644800000",
		},
		{
			name:  "positive delay rounds target instant up",
			now:   time.Date(2026, 12, 7, 12, 0, 0, 850_000, time.UTC),
			delay: 9_999_950_000 * time.Nanosecond,
			want:  "1796644810001",
		},
		{
			name:  "exact millisecond boundary does not add extra millisecond",
			now:   time.Date(2026, 12, 7, 12, 0, 0, 200_000, time.UTC),
			delay: 800 * time.Microsecond,
			want:  "1796644800001",
		},
		{
			name:  "one nanosecond delay rounds up to next millisecond",
			now:   time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC),
			delay: time.Nanosecond,
			want:  "1796644800001",
		},
		{
			name:  "negative unix time with fractional millisecond rounds up",
			now:   time.Date(1969, 12, 31, 23, 59, 59, 500_000, time.UTC),
			delay: time.Millisecond,
			want:  "-998",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fc fakeClock
			fc.clock.StopAt(tc.now)
			ctx := scope.With(t.Context(), &fc)

			if got := unixMilli(ctx, tc.delay); got != tc.want {
				t.Errorf("unixMilli(%v) at %s = %s, want %s", tc.delay, tc.now.Format(time.RFC3339Nano), got, tc.want)
			}
		})
	}
}
