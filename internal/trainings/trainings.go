package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)
// необходимые ошибки
var (
	errConvSteps = errors.New("ошибка преобразования шагов")
	errNubmerOfStepsNeg = errors.New("количество шагов 0 или отрицательно")
	errDataNum = errors.New("ошибка количества вводных параметров")
	errTypeOfTraining = errors.New("тип тренировки не должен быть пустым")
	errConvTime = errors.New("ошибка конвертации времени или время отрицательное")
	errTimeNeg = errors.New("нулевая или отрицательная продолжительность")
)
// структура хранящая все данные о тренировке
type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}
// метод который парсит строку с данными о тренировке на слайс строк
func (t *Training) Parse(datastring string) (err error) {
	parseData := strings.Split(datastring,",")
	if len(parseData) != 3 { // проверка что пришло нужное количествой значений
		t.Steps = 0
		t.TrainingType = ""
		t.Duration = 0
		return errDataNum
	}
		numberOfSteps, err := strconv.Atoi(parseData[0])
		if err != nil{ // проверка на ошибку конвертации шагов
				t.Steps = 0
				t.TrainingType = ""
				t.Duration = 0
				return errConvSteps
		}
		if numberOfSteps <=0 {
				t.Steps = 0
				t.TrainingType = ""
				t.Duration = 0
				return errNubmerOfStepsNeg //проверка на 0 и отриц количество шагов
		}
		t.Steps = numberOfSteps
		// проверка на пустые данные о тренировке
		if len(parseData[1]) == 0 {
				t.Steps = 0
				t.TrainingType = ""
				t.Duration = 0
				return errTypeOfTraining
		}
		t.TrainingType = parseData[1]
		// преобразование 3 строки в слайсе во время
		trainingTime, err := time.ParseDuration(parseData[2])
		if err != nil { // проверка на ошибку преобразования
				t.Steps = 0
				t.TrainingType = ""
				t.Duration = 0
			return errConvTime
		}
		if trainingTime <= 0 {
				t.Steps = 0
				t.TrainingType = ""
				t.Duration = 0
			return errTimeNeg // проверка времени на нулевое значение и отрицательность
		}
		t.Duration = trainingTime
		return err
}		
// метод формирует строку в зависимости от типа тренировки
func (t Training) ActionInfo() (string, error) {
	var cal float64
	var err error
	if t.TrainingType == "Бег"{
		cal, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	} else if t.TrainingType == "Ходьба"{
		cal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	} else {
		return "", errors.New("неизвестный тип тренировки")
	}
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	
	
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, meanSpeed, cal), err
}
