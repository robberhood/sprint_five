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
	// TODO: реализовать функцию
	if steps <= 0 || weight < 20.0 || height < 0.4 || duration <= 0 {
		return 0, errors.New("incorrect input data(steps, weight and height must be realistic)")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	spentCalories := duration.Minutes() * meanSpeed * weight / minInH

	return spentCalories * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight < 20.0 || height < 0.4 || duration <= 0 {
		return 0, errors.New("incorrect input data(steps, weight and height must be realistic)")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	spentCalories := duration.Minutes() * meanSpeed * weight / minInH

	return spentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height < 0.4 || duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)

	averageSpeed := distance / duration.Hours()
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height < 0.4 {
		return 0
	}
	lengthStep := height * stepLengthCoefficient
	return lengthStep * float64(steps) / mInKm
}
