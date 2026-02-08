package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	runningSpentCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return runningSpentCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("invalid data, the count of steps should be positive")
	}

	if weight <= 0 {
		return 0, errors.New("invalid data, the weight should be positive")
	}

	if height <= 0 {
		return 0, errors.New("invalid data, the height should be positive")
	}

	if duration.Seconds() <= 0 {
		return 0, errors.New("invalid data, the duration should be positive")
	}

	durationInMinutes := duration.Minutes()
	avgSpeed := MeanSpeed(steps, height, duration)

	return (weight * avgSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration.Seconds() <= 0 {
		return 0
	}
	durationInHours := duration.Hours()

	return Distance(steps, height) / durationInHours
}

func Distance(steps int, height float64) float64 {
	return float64(steps) * (height * stepLengthCoefficient) / float64(mInKm)
}
