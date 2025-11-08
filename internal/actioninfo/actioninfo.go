package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, set := range dataset {
		if err := dp.Parse(set); err != nil {
			log.Print(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Print(err)
			continue
		}
		fmt.Println(info)
	}
}
