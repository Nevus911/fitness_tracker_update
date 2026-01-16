package spentenergy

import (
	"time"
	"errors"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// объявляем необходимые ошибки
	var (
		errNuberOfStepsNeg = errors.New("количество шагов 0 или отрицательно")
		errWeight = errors.New("вес должен быть больше 0")
		errHeight = errors.New("рост должен быть больше 0")
		errDuration = errors.New("время должно быть больше 0")
	)
	// проверка шагов, веса, роста и времени на 0 и отрицательность
	if steps <= 0 {
		return 0, errNuberOfStepsNeg
	}
	if weight <= 0{
		return 0, errWeight
	}
	if height <= 0 {
		return 0, errHeight
	}
	if duration <= 0 {
		return 0, errDuration
	}
	// расчет калорий при беге 
	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	walkSpentcalories := ((weight * averageSpeed * durationInMinutes) / minInH)*walkingCaloriesCoefficient
	return walkSpentcalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	var (
		errNuberOfStepsNeg = errors.New("количество шагов 0 или отрицательно")
		errWeight = errors.New("вес должен быть больше 0")
		errHeight = errors.New("рост должен быть больше 0")
		errDuration = errors.New("время должно быть больше 0")
	)
	// проверка шагов, веса, роста и времени на 0 и отрицательность
	if steps <= 0 {
		return 0, errNuberOfStepsNeg
	}
	if weight <= 0{
		return 0, errWeight
	}
	if height <= 0 {
		return 0, errHeight
	}
	if duration <= 0 {
		return 0, errDuration
	}
	// расчет калорий при беге
	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	runSpentcalories := (weight * averageSpeed * durationInMinutes) / minInH
	return runSpentcalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 { // проверка отрицательных шагов
		return 0
	}
	if duration <= 0 { // проверяем переданное время на 0 и отрицательность возвращаем 0
		return 0
	}
	averageSpeed := Distance(steps, height)/duration.Hours() // рассчет и возвращение средней скорости
	return  averageSpeed
}

func Distance(steps int, height float64) float64 {
	stepLength := height*stepLengthCoefficient // рассчитываем длину шага
	distM := float64(steps)*stepLength // дистанция в метрах
	distKm := distM/mInKm // дистанция в километрах
	return distKm // функция возвращаем дистанцию в километрах
}
