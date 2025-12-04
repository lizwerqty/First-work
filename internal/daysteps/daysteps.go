package daysteps

import (
	"fmt"
	"log"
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
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid format: %s", data)
	}

	stepStr := parts[0]
	durationStr := parts[1]

	if strings.TrimSpace(stepStr) != stepStr {
		return 0, 0, fmt.Errorf("invalid number of steps %q", stepStr)
	}

	if strings.TrimSpace(durationStr) != durationStr {
		return 0, 0, fmt.Errorf("invalid duration %q", durationStr)
	}

	steps, err := strconv.Atoi(stepStr)
	if err != nil || steps <= 0 {
		return 0, 0, fmt.Errorf("invalid number of steps %s", stepStr)
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		return 0, 0, fmt.Errorf("invalid duration %s", durationStr)
	}

	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("Ошибка обработки данных %s: %v\n", data, err)
		return ""
	}

	if steps <= 0 {
		log.Printf("Ошибка обработки данных %s: количество шагов некорректно\n", data)
		return ""
	}
	if duration <= 0 {
		log.Printf("Ошибка обработки данных %s: длительность некорректна\n", data)
		return ""
	}
	distance := (float64(steps) * stepLength) / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("Ошибка расчета калорий для данных %s: %v\n", data, err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
