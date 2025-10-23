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
	// делим строку по запятой, должно получиться 3 части: шаги, активность, время
	parts := strings.Split(data, ",")
	
	// проверяем что у нас ровно 3 части
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных: ожидается формат 'шаги,активность,продолжительность'")
	}
	
	// берем первую часть - количество шагов, убираем пробелы
	stepsStr := strings.TrimSpace(parts[0])
	// пытаемся превратить в число
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверный формат количества шагов: %v", err)
	}
	
	// проверяем что шагов больше нуля
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	
	// берем вторую часть - вид активности (ходьба или бег)
	activity := strings.TrimSpace(parts[1])
	
	// берем третью часть - время, убираем пробелы
	durationStr := strings.TrimSpace(parts[2])
	// пытаемся превратить в время
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверный формат продолжительности: %v", err)
	}
	
	// проверяем что время больше нуля
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	
	// если все ок, возвращаем все что получили
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	// считаю длину одного шага: рост человека умножаю на коэффициент
	stepLength := height * stepLengthCoefficient
	
	// считаю общую дистанцию: количество шагов умножаю на длину одного шага
	distanceMeters := float64(steps) * stepLength
	
	// перевожу метры в километры: делю на 1000
	distanceKm := distanceMeters / mInKm
	
	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// если время равно нулю или меньше, возвращаю ноль
	if duration <= 0 {
		return 0
	}
	
	// вызываю функцию distance чтобы посчитать дистанцию
	dist := distance(steps, height)
	
	// считаю скорость: дистанцию делю на время в часах
	hours := duration.Hours()
	speed := dist / hours
	
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// вызываю parseTraining чтобы разобрать строку с данными
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		// если что-то пошло не так, пишу ошибку в лог и возвращаю её
		log.Println(err)
		return "", err
	}
	
	// считаю дистанцию и скорость для всех видов тренировок
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	
	// проверяю какой тип тренировки был передан
	switch activity {
	case "Ходьба":
		// если ходьба, считаю калории для ходьбы
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		// делаю красивую строку с результатами
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity, duration.Hours(), dist, speed, calories), nil
			
	case "Бег":
		// если бег, считаю калории для бега
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		// делаю красивую строку с результатами
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity, duration.Hours(), dist, speed, calories), nil
			
	default:
		// если неизвестный тип тренировки, возвращаю ошибку
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// проверяю что все параметры корректные
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	
	// вызываю meanSpeed чтобы посчитать среднюю скорость
	speed := meanSpeed(steps, height, duration)
	
	// перевожу время в минуты
	durationInMinutes := duration.Minutes()
	
	// считаю калории по формуле: вес * скорость * время в минутах, потом делю на 60
	calories := (weight * speed * durationInMinutes) / minInH
	
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// проверяю что все параметры корректные
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	
	// вызываю meanSpeed чтобы посчитать среднюю скорость
	speed := meanSpeed(steps, height, duration)
	
	// перевожу время в минуты
	durationInMinutes := duration.Minutes()
	
	// считаю калории по формуле: вес * скорость * время в минутах, потом делю на 60
	calories := (weight * speed * durationInMinutes) / minInH
	
	// для ходьбы умножаю на специальный коэффициент (получается меньше калорий чем при беге)
	calories *= walkingCaloriesCoefficient
	
	return calories, nil
}
