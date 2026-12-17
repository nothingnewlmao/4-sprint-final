package spentcalories

import (
	"time"
	"errors"
	"strings"
	"strconv"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	error := errors.New("неверно введены данные")

	parts := strings.Split(data, ",")

	if (len(parts) != 3) {
		return 0, "", time.Duration(0), error
	}

	steps, err := strconv.Atoi(parts[0])

	if (err != nil || steps <= 0) {
		return 0, "", time.Duration(0), error
	}

	activityDuration, err := time.ParseDuration(parts[2])

	if (err != nil || activityDuration <= 0) {
		return 0, "", time.Duration(0), error
	}

	return steps, parts[1], activityDuration, nil 
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	distance := stepLength * float64(steps) / mInKm
	
	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if (duration <= 0) {
		return 0
	}

	dist := distance(steps, height)

	midVelocity := dist / time.Duration(duration).Hours()

	return midVelocity
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	panic("TODO")
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	error := errors.New("введены некорректные значения")

	if (steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0) {
		return 0.0, error
	}

	meanSpeedVal := meanSpeed(steps, height, duration)
	calories := (duration.Minutes() * weight * meanSpeedVal) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)

	if (err != nil) {
		return 0.0, err
	}

	return calories * walkingCaloriesCoefficient, nil
}
