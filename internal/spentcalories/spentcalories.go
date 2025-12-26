package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"math"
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
		return 0, "", 0, fmt.Errorf("неверный формат данных")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования шагов: %v", err)
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть положительным")
	}

	activityType := strings.TrimSpace(parts[1])

	if activityType == "" {
		return 0, "", 0, fmt.Errorf("вид активности не может быть пустым")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования длительности: %v", err)
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("длительность должна быть положительной")
	}

	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}

	if height <= 0 {
		return (float64(steps) * lenStep) / mInKm
	}

	stepLength := height * stepLengthCoefficient

	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	if steps <= 0 {
		return 0
	}

	dist := distance(steps, height)

	if dist <= 0 {
		return 0
	}

	hours := duration.Hours()

	if hours <= 0 {
		return 0
	}

	speed := dist / hours

	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка получения данных тренировки:", err)
		return "", err
	}

	var calories float64
	var caloriesErr error

	switch activityType {
	case "Ходьба":
		calories, caloriesErr = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":
		calories, caloriesErr = RunningSpentCalories(steps, weight, height, duration)
	default:
		err := fmt.Errorf("неизвестный тип тренировки: %s", activityType)
		log.Println(err)
		return "", err
	}

	if caloriesErr != nil {
		log.Println("Ошибка расчета затраченных каллорий:", caloriesErr)
		return "", caloriesErr
	}

	durationHours := duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\n", activityType)
	result += fmt.Sprintf("Длительность: %.2f ч.\n", durationHours)
	result += fmt.Sprintf("Дистанция: %.2f км.\n", distance(steps, height))
	result += fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed(steps, height, duration))
	result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}

	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}

	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}

	if duration <= 0 {
		return 0, errors.New("длительность должна быть положительной")
	}

	speed := meanSpeed(steps, height, duration)

	if speed <= 0 {
		return 0, errors.New("не удалось рассчитать среднюю скорость")
	}

	durationMinutes := duration.Minutes()

	calories := (weight * speed * durationMinutes) / minInH

	return math.Round(calories*100) / 100, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}

	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}

	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}

	if duration <= 0 {
		return 0, errors.New("длительность должна быть положительной")
	}

	speed := meanSpeed(steps, height, duration)

	if speed <= 0 {
		return 0, errors.New("не удалось рассчитать среднюю скорость")
	}

	durationMinutes := duration.Minutes()

	baseCalories := (weight * speed * durationMinutes) / minInH

	calories := baseCalories * walkingCaloriesCoefficient

	caloriesStr := fmt.Sprintf("%.2f", calories)
	caloriesRounded, _ := strconv.ParseFloat(caloriesStr, 64)

	return caloriesRounded, nil
}
