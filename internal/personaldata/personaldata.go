package personaldata

import "fmt"
//создаем структуру пользователя
type Personal struct {
	Name   string
	Weight float64
	Height float64
}
// метод выводящий данные пользователя на экран
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
