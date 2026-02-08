package actioninfo

import "fmt"

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, line := range dataset {
		if err := dp.Parse(line); err != nil {
			fmt.Printf("Error parsing line %d - %s : %v", i+1, line, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Error getting action info %d - %s : %v", i+1, line, err)
			continue
		}

		fmt.Println(info)
	}
}
