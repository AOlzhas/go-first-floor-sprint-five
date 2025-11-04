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
	parts := strings.Split(data, ",") // ВАЖНО: не TrimSpace у всей строки
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("daysteps: некорректный формат данных: нужно 'шаги,длительность'")
	}

	rawSteps := parts[0]
	// Запрещаем пробелы вокруг числа шагов
	if rawSteps != strings.TrimSpace(rawSteps) {
		return 0, 0, fmt.Errorf("daysteps: количество шагов должно быть числом без пробелов")
	}

	steps, err := strconv.Atoi(rawSteps) // без TrimSpace — пробелы вызовут ошибку
	if err != nil || steps <= 0 {
		return 0, 0, fmt.Errorf("daysteps: количество шагов должно быть > 0")
	}

	rawDur := parts[1] // без TrimSpace — формат должен быть строгим (например, "1h30m")
	dur, err := time.ParseDuration(rawDur)
	if err != nil || dur <= 0 {
		return 0, 0, fmt.Errorf("daysteps: не удалось прочитать длительность")
	}

	return steps, dur, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, dur, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distanceKm := (float64(steps) * stepLength) / float64(mInKm)

	kcal, err := spentcalories.WalkingSpentCalories(steps, weight, height, dur)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, kcal,
	)
}
