package basic

import (
	"encoding/json"
	"fmt"
)

type Calc1Result struct {
	Divider int    `json:"divider"`
	Result  string `json:"result"`
}

func Calc1(a, b int) (string, error) {
	// timeNow := time.Now()

	if b < 1 {
		return "", fmt.Errorf("b value must be greater than zero")
	}

	result := fmt.Sprintf("the result is : %d", a/b)

	jsonResult, _ := json.Marshal(&Calc1Result{
		Divider: b,
		Result:  result,
	})

	// log.Println("execution time : ", time.Since(timeNow).String())
	return string(jsonResult), nil
}
