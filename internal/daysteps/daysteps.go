package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	error := errors.New("ошибка в данных")

	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid steps format: %w", err)
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("steps must be greater than 0")
	}

	spentTime, err := time.ParseDuration(parts[1])
	if err != nil || spentTime <= 0 {
		return 0, time.Duration(0), error
	}

	return steps, spentTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)

	if err != nil {
		fmt.Println(err)

		return ""
	}

	if steps == 0 {
		return ""
	}

	dist := float64(steps) * stepLength
	distInKms := dist / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if (err != nil) {
		fmt.Println(err)

		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distInKms, calories)
}
