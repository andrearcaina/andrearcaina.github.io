package hevy

import "time"

// MockSummary provides stable development data without launching Playwright or Chromium.
func MockSummary(now time.Time) WorkoutSummary {
	firstWeek := startOfWeek(now).AddDate(0, 0, -7*(activityWeeks-1))
	weeks := make([]WorkoutWeek, activityWeeks)
	for i, minutes := range [activityWeeks]int{180, 240, 175, 250, 180, 165, 220, 160, 245, 150, 250, 175} {
		weeks[i] = WorkoutWeek{
			StartDate:       firstWeek.AddDate(0, 0, 7*i).Format(time.DateOnly),
			Workouts:        (minutes + 59) / 60,
			DurationSeconds: minutes * 60,
			VolumeLbs:       float64(minutes * 375),
		}
	}
	return WorkoutSummary{
		Month:           now.Format("January"),
		Year:            now.Year(),
		MonthNumber:     int(now.Month()),
		Workouts:        6,
		DurationSeconds: 5*60*60 + 53*60,
		VolumeLbs:       85915,
		WorkoutDays:     []int{3, 4, 6, 9, 10, 11},
		WeeklyActivity:  weeks,
		IsMock:          true,
		RecentWorkout: &WorkoutPreview{
			Date:            now.Format("Jan 2, 2006"),
			Title:           "Functional leg day",
			URL:             "https://hevy.com",
			DurationSeconds: 52 * 60,
			VolumeLbs:       0,
			Sets:            9,
			Records:         3,
		},
	}
}
