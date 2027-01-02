package hevy

import (
	"sort"
	"time"
)

const (
	activityWeeks     = 12
	poundsPerKilogram = 2.2046226218
)

func startOfWeek(date time.Time) time.Time {
	daysSinceMonday := (int(date.Weekday()) + 6) % 7
	return time.Date(date.Year(), date.Month(), date.Day()-daysSinceMonday, 0, 0, 0, 0, date.Location())
}

func summarize(workouts []workout, now time.Time) WorkoutSummary {
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	summary := WorkoutSummary{
		Month:          startOfMonth.Format("January"),
		Year:           now.Year(),
		MonthNumber:    int(now.Month()),
		WorkoutDays:    []int{},
		WeeklyActivity: make([]WorkoutWeek, activityWeeks),
	}
	days := map[int]struct{}{}
	firstWeek := startOfWeek(now).AddDate(0, 0, -7*(activityWeeks-1))
	weekIndexes := make(map[string]int, activityWeeks)
	for i := range summary.WeeklyActivity {
		date := firstWeek.AddDate(0, 0, 7*i).Format(time.DateOnly)
		summary.WeeklyActivity[i].StartDate = date
		weekIndexes[date] = i
	}

	var latest *workout
	for i := range workouts {
		workout := &workouts[i]
		start := workout.StartTime.In(now.Location())
		if start.After(now) {
			continue
		}
		if latest == nil || start.After(latest.StartTime.Time) {
			latest = workout
		}

		duration := 0
		if workout.EndTime.After(start) {
			duration = int(workout.EndTime.Sub(start).Seconds())
		}
		volume := workout.EstimatedVolumeKg * poundsPerKilogram
		if index, ok := weekIndexes[startOfWeek(start).Format(time.DateOnly)]; ok {
			week := &summary.WeeklyActivity[index]
			week.Workouts++
			week.DurationSeconds += duration
			week.VolumeLbs += volume
		}
		if start.Before(startOfMonth) {
			continue
		}

		summary.Workouts++
		days[start.Day()] = struct{}{}
		summary.DurationSeconds += duration

		summary.VolumeLbs += volume
	}

	if latest != nil {
		summary.RecentWorkout = preview(*latest, now.Location())
	}
	for day := range days {
		summary.WorkoutDays = append(summary.WorkoutDays, day)
	}
	sort.Ints(summary.WorkoutDays)
	return summary
}

func preview(workout workout, location *time.Location) *WorkoutPreview {
	id := workout.ShortID
	if id == "" {
		id = workout.ID
	}

	result := &WorkoutPreview{
		Date:      workout.StartTime.In(location).Format("Jan 2, 2006"),
		Title:     workout.Name,
		URL:       "https://hevy.com/workout/" + id,
		VolumeLbs: workout.EstimatedVolumeKg * poundsPerKilogram,
	}
	if !workout.EndTime.IsZero() && workout.EndTime.After(workout.StartTime.Time) {
		result.DurationSeconds = int(workout.EndTime.Sub(workout.StartTime.Time).Seconds())
	}
	for _, exercise := range workout.Exercises {
		result.Sets += len(exercise.Sets)
		for _, set := range exercise.Sets {
			result.Records += len(set.PRs)
		}
	}

	return result
}
