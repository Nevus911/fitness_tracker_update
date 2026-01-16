package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)
// структура с данными о дневных прогулках
type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}
// парсинг строки с данными о прогулках
func (ds *DaySteps) Parse(datastring string) (err error) {
	var (
	// возможные ошибки
	errIncomData = errors.New("неверные входящие данные")
	errConvSteps = errors.New("ошибка преобразования шагов")
	errNubmerOfStepsNeg = errors.New("количество шагов 0 или отрицательно")
	errConvTime = errors.New("ошибка конвертации времени или время отрицательное")
	errTimeNeg = errors.New("нулевая или отрицательная продолжительность")
)
	parseData := strings.Split(datastring, ",") // парсим строку на слайс строк
	if len(parseData) != 2 {
		ds.Steps = 0
		ds.Duration = 0
		return errIncomData // отсекаем все значения если их не два
	}
		numberOfSteps, err := strconv.Atoi(parseData[0]) // конвертация строки в число
			if err != nil{ // проверка на ошибку конвертации
				ds.Steps = 0
				ds.Duration = 0
				return errConvSteps
			}
			if numberOfSteps <=0 {
				ds.Steps = 0
				ds.Duration = 0
				return errNubmerOfStepsNeg //проверка на 0 и отриц количество шагов
			}
			ds.Steps = numberOfSteps

			walkingTime, err := time.ParseDuration(parseData[1]) // преобразуем вторую строку из полученного слайса в time.Duration
			if err != nil { // проверка на ошибку преобразования
				ds.Steps = 0
				ds.Duration = 0
				return errConvTime
			}
			if walkingTime <= 0 {
				ds.Steps = 0
				ds.Duration = 0
				return errTimeNeg // проверка времени на нулевое значение и отрицательность
			}
			ds.Duration = walkingTime
			return nil
}
// метод формирующий строку с даннми о прогулке
func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, cal), nil
}
