package daysteps

import (
	"errors"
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
	if data == "" {
		return 0, 0, errors.New("пустая строка данных")
	}

	parts := strings.Split(data, ",")

	if len(parts) != 2 {
		return 0, 0, errors.New("неверный формат данных, ожидается: шаги,длительность")
	}

	stepsStr := parts[0]
	durationStr := parts[1]

	if stepsStr != strings.TrimSpace(stepsStr) || durationStr != strings.TrimSpace(durationStr) {
		return 0, 0, errors.New("неверный формат данных")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, errors.New("неверный формат количества шагов: " + err.Error())
	}

	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть положительным числом")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(durationStr))
	if err != nil {
		return 0, 0, errors.New("неверный формат длительности: " + err.Error())
	}

	if duration <= 0 {
		return 0, 0, errors.New("длительность должна быть положительной")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("Ошибка при парсинге данных: %v\n", err)
		return ""
	}

	if steps <= 0 {
		fmt.Println("Количество шагов должно быть больше 0")
		return ""
	}

	distanceMeters := float64(steps) * stepLength

	distanceKm := distanceMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("Ошибка расчета затраченных каллорий: %v\n", err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", steps)
	result += fmt.Sprintf("Дистанция составила %.2f км.\n", distanceKm)
	result += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result
}
