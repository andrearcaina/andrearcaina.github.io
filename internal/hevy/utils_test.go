package hevy

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSummarizeFiltersMonthAndFutureWorkouts(t *testing.T) {
	location := time.FixedZone("Toronto", -4*60*60)
	now := time.Date(2026, 10, 27, 12, 0, 0, 0, location)
	workouts := []workout{
		{ID: "old", StartTime: flexibleTime{Time: time.Date(2026, 9, 30, 10, 0, 0, 0, location)}},
		{ID: "valid-1", ShortID: "v1", StartTime: flexibleTime{Time: time.Date(2026, 10, 25, 10, 0, 0, 0, location)}, EndTime: flexibleTime{Time: time.Date(2026, 10, 25, 11, 30, 0, 0, location)}, EstimatedVolumeKg: 10},
		{ID: "valid-2", StartTime: flexibleTime{Time: time.Date(2026, 10, 27, 11, 0, 0, 0, location)}},
		{ID: "future", StartTime: flexibleTime{Time: time.Date(2026, 10, 28, 10, 0, 0, 0, location)}},
	}

	got := summarize(workouts, now)
	if got.Workouts != 2 || got.DurationSeconds != 5400 || len(got.WorkoutDays) != 2 || got.WorkoutDays[0] != 25 || got.WorkoutDays[1] != 27 {
		t.Fatalf("summary = %#v", got)
	}
	if got.RecentWorkout == nil || got.RecentWorkout.URL != "https://hevy.com/workout/valid-2" {
		t.Fatalf("recent workout = %#v", got.RecentWorkout)
	}
	weeks := got.WeeklyActivity
	if len(weeks) != 12 ||
		weeks[0] != (WorkoutWeek{StartDate: "2026-08-10"}) ||
		weeks[7] != (WorkoutWeek{StartDate: "2026-09-28", Workouts: 1}) ||
		weeks[10] != (WorkoutWeek{StartDate: "2026-10-19", Workouts: 1, DurationSeconds: 5400, VolumeLbs: 22.046226218}) ||
		weeks[11] != (WorkoutWeek{StartDate: "2026-10-26", Workouts: 1}) {
		t.Fatalf("weekly activity = %#v", weeks)
	}
}

func TestSummarizeKeepsLatestWorkoutAcrossYears(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	got := summarize([]workout{
		{ID: "last-year", StartTime: flexibleTime{Time: now.AddDate(0, 0, -1)}},
	}, now)
	if got.Workouts != 0 || len(got.WorkoutDays) != 0 {
		t.Fatalf("previous year's workout affected current month: %#v", got)
	}
	if got.RecentWorkout == nil || got.RecentWorkout.URL != "https://hevy.com/workout/last-year" {
		t.Fatalf("recent workout = %#v", got.RecentWorkout)
	}
}

func TestPreviewCountsSetsAndRecords(t *testing.T) {
	location := time.UTC
	item := workout{
		ID:                "workout-id",
		StartTime:         flexibleTime{Time: time.Date(2026, 10, 27, 14, 0, 0, 0, location)},
		EndTime:           flexibleTime{Time: time.Date(2026, 10, 27, 14, 45, 0, 0, location)},
		Name:              "Upper body",
		EstimatedVolumeKg: 12.5,
		Exercises:         []exercise{{Sets: []set{{PRs: []json.RawMessage{{}, {}}}, {}}}},
	}

	got := preview(item, location)
	if got.URL != "https://hevy.com/workout/workout-id" || got.Title != "Upper body" || got.Sets != 2 || got.Records != 2 || got.DurationSeconds != 2700 {
		t.Fatalf("preview = %#v", got)
	}
}
