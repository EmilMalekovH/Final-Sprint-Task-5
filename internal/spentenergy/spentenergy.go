package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories рассчитывает количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps must be greater than zero")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than zero")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be greater than zero")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than zero")
	}

	speed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	calories := weight * speed * durationMinutes / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

// RunningSpentCalories рассчитывает количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps must be greater than zero")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than zero")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be greater than zero")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than zero")
	}

	speed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	calories := weight * speed * durationMinutes / minInH

	return calories, nil
}

// MeanSpeed рассчитывает среднюю скорость в километрах в час.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	return distance / duration.Hours()
}

// Distance рассчитывает пройденную дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := float64(steps) * stepLength / mInKm

	return distance
}
