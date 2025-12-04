package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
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
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("invalid format: %s", data)
	}

	stepStr := strings.TrimSpace(parts[0])
	typeStr := strings.TrimSpace(parts[1])
	durationStr := strings.TrimSpace(parts[2])

	steps, err := strconv.Atoi(stepStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid number of steps %s: %v", stepStr, err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("number of steps must be > 0, not %d", steps)
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid duration %s: %v", durationStr, err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("duration must be > 0, not %s", duration)
	}
	return steps, typeStr, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var speed, dist, calories float64

	switch activity {
	case "Бег":
		speed = meanSpeed(steps, height, duration)
		dist = distance(steps, height)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		speed = meanSpeed(steps, height, duration)
		dist = distance(steps, height)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		err := fmt.Errorf("неизвестный тип тренировки - %s", activity)
		log.Println(err)
		return "", err
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), dist, speed, calories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be > 0, not %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weight must be > 0, not %.1f", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be > 0, not %.2f", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be > 0, not %s", duration)
	}

	speed := meanSpeed(steps, height, duration)
	result := (weight * speed * duration.Minutes()) / float64(minInH)
	return result, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be > 0, not %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weight must be > 0, not %.1f", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be > 0, not %.2f", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be > 0, not %s", duration)
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / float64(minInH)
	return calories * walkingCaloriesCoefficient, nil
}
