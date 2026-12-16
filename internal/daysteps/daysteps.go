package daysteps

import (
	"errors"
	"strings"
	"time"
	"strconv"
)

const (
	// Длина одного шага в метрах
	// stepLength = 0.65
	// Количество метров в одном километре
	// mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	error := errors.New("ошибка в данных")

	if (len(parts) != 2) {
		return 0, time.Duration(0), error
	}

	steps, err := strconv.Atoi(parts[0])
	if (err != nil || steps <= 0) {
		return 0, time.Duration(0), error
	}

	spentTime, err := time.ParseDuration(parts[1])
	if (err != nil || spentTime <= 0) {
		return 0, time.Duration(0), error
	}

	return steps, spentTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	return ""
}
