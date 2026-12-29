package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("notifications:prune").Daily()
	s.Command("appointments:remind").EveryMinute().WithoutOverlapping()
	s.Command("appointments:expire").EveryMinute().WithoutOverlapping()
	s.Command("waitlist:prune").Daily()
	s.Command("exports:prune").Hourly()
	s.Command("vendors:refresh-availability").EveryFiveMinutes().WithoutOverlapping()
	s.Command("reviews:publish").Hourly().WithoutOverlapping()
	s.Command("reviews:remind").Hourly().WithoutOverlapping()
}
