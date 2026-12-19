package actioninfo

import (
	"fmt"
	"log"
	"strings"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("строка %d: %v", i+1, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("строка %d: %v", i+1, err)
			continue
		}

		fmt.Println(strings.TrimSuffix(info, "\n"))
	}
}
