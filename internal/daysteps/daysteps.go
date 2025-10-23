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
	// делим строку по запятой, получаем массив из двух частей
	parts := strings.Split(data, ",")
	
	// проверяем что у нас ровно 2 части (шаги и время)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных: ожидается формат 'шаги,продолжительность'")
	}
	
	// берем первую часть - это количество шагов
	stepsStr := strings.TrimSpace(parts[0])
	
	// проверяем что в строке с шагами нет пробелов в начале или конце
	if stepsStr != parts[0] {
		return 0, 0, fmt.Errorf("неверный формат количества шагов: содержит пробелы")
	}
	
	// проверяем что строка не пустая
	if stepsStr == "" {
		return 0, 0, fmt.Errorf("неверный формат количества шагов: пустая строка")
	}
	
	// пытаемся превратить строку в число
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат количества шагов: %v", err)
	}
	
	// проверяем что шагов больше нуля
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	
	// берем вторую часть - это время
	durationStr := strings.TrimSpace(parts[1])
	// пытаемся превратить строку в время
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат продолжительности: %v", err)
	}
	
	// проверяем что время больше нуля
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	
	// если все хорошо, возвращаем результат
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// здесь получаю данные о количестве шагов и продолжительности прогулки с помощью функции parsePackage()
	steps, duration, err := parsePackage(data)
	if err != nil {
		// если что-то пошло не так, пишу ошибку в лог и возвращаю пустую строку
		log.Println(err)
		return ""
	}
	
	// еще раз проверяю что шагов больше нуля (на всякий случай)
	if steps <= 0 {
		return ""
	}
	
	// считаю дистанцию в метрах: количество шагов умножаю на длину одного шага
	distanceMeters := float64(steps) * stepLength
	
	// перевожу метры в километры: делю на 1000
	distanceKm := distanceMeters / mInKm
	
	// вызываю функцию из другого пакета чтобы посчитать калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		// если не получилось посчитать калории, тоже пишу в лог и возвращаю пустую строку
		log.Println(err)
		return ""
	}
	
	// делаю красивую строку с результатами и возвращаю её
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", 
		steps, distanceKm, calories)
}
