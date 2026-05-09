package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(dataString string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("error parsing %s: %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("error getting action info: %v", err)
			continue
		}

		fmt.Println(info)
	}
}
