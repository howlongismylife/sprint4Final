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

// parsePackage парсит строку формата "678,0h50m".
func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных: ожидалось 'шаги, длительность'")
	}

	// Тесты требуют: пробелы вокруг количества шагов — считать ошибкой.
	stepsStr := parts[0]
	durStr := strings.TrimSpace(parts[1])

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования количества шагов: %v", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	d, err := time.ParseDuration(durStr)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования длительности: %v", err)
	}
	if d <= 0 {
		return 0, 0, fmt.Errorf("длительность должна быть больше 0")
	}

	return steps, d, nil
}

// DayActionInfo парсит data, вычисляет дистанцию и калории и возвращает строку-отчёт.
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		// Тесты перехватывают лог стандартного пакета log — поэтому используем log.Println
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm

	// Вызов функции расчёта калорий из пакета spentcalories
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	// Никаких лишних пробелов после '\n' и добавляем завершающий перевод строки.
	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories,
	)

	return result
}
