package spentcalories

import (
	"errors"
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
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("invalid data")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, errors.New("invalid steps")
	}
	duration, err := time.ParseDuration(parts[2])
	if err != nil || duration <= 0 {
		return 0, "", 0, errors.New("invalid duration")
	}
	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := float64(steps) * stepLength / float64(mInKm)
	return distance
}
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distanceSum := distance(steps, height)
	durationHours := duration.Hours()
	meanSpeed := distanceSum / durationHours
	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch activity {
	case "Бег":
		distanceSum := distance(steps, height)
		meanSpeedSum := meanSpeed(steps, height, duration)
		caloriesSum, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", "Бег", duration.Hours(), distanceSum, meanSpeedSum, caloriesSum), nil

	case "Ходьба":
		distanceSum := distance(steps, height)
		meanSpeedSum := meanSpeed(steps, height, duration)
		caloriesSum, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", "Ходьба", duration.Hours(), distanceSum, meanSpeedSum, caloriesSum), nil

	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, errors.New("invalid data")
	}
	meanSpeedSum := meanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	calories := (weight * meanSpeedSum * durationMin) / float64(minInH)
	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("invalid steps")
	}
	if weight <= 0 || height <= 0 {
		return 0, errors.New("invalid data")
	}
	if duration <= 0 {
		return 0, errors.New("invalid duration")
	}
	meanSpeedSum := meanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	calories := (weight * meanSpeedSum * durationMin) / float64(minInH)
	caloriesSum := calories * walkingCaloriesCoefficient
	return caloriesSum, nil
}
