package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {

	//var err error

	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)
			break
		}
		s, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			break
		}
		fmt.Println(s)
	}
}
