package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, ch := range dataset {
        if err := dp.Parse(ch); err != nil {
            log.Printf("Ошибка при вызове Parse для данных %s : %v", ch, err)
            continue
		}
		res, err := dp.ActionInfo()
        if err != nil {
            log.Printf("Ошибка при вызове ActionInfo: %v", err)
        } else {
            fmt.Println(res)
        }
    }
}