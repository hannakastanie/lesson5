package actioninfo

import (
	"fmt"
	"log"
	"os"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	logger := log.New(os.Stdout, "", 0)
	if len(dataset) == 0{
		return
	}
	for _, data := range dataset{
		err := dp.Parse(data)
		if err != nil{
			logger.Println(err)
			continue
		}
	}
	information, err := dp.ActionInfo()
	if err != nil{
		logger.Println(err)
	}
	fmt.Print(information)
}
