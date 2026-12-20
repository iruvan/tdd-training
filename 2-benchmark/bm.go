package benchmark

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	jsoniter "github.com/json-iterator/go"
)

type Calc1Result struct {
	Divider int    `json:"divider"`
	Result  string `json:"result"`
}

func Calc1V2(a, b int) (string, error) {
	// timeNow := time.Now()

	if b < 1 {
		return "", errors.New("b value must be greater than zero")
	}

	result := fmt.Sprintf("the result is : %d", a/b)

	jsonResult, _ := json.Marshal(&Calc1Result{
		Divider: b,
		Result:  result,
	})

	// log.Println("execution time : ", time.Since(timeNow).String())
	return string(jsonResult), nil
}

func Calc1V3(a, b int) (string, error) {
	// timeNow := time.Now()

	if b < 1 {
		return "", errors.New("b value must be greater than zero")
	}

	result := "the result is : " + strconv.Itoa(a/b)

	jsonResult, _ := json.Marshal(&Calc1Result{
		Divider: b,
		Result:  result,
	})

	// log.Println("execution time : ", time.Since(timeNow).String())
	return string(jsonResult), nil
}

var jsonIter = jsoniter.ConfigCompatibleWithStandardLibrary

func Calc1V4(a, b int) (string, error) {
	// timeNow := time.Now()

	if b < 1 {
		return "", errors.New("b value must be greater than zero")
	}

	result := "the result is : " + strconv.Itoa(a/b)

	jsonResult, _ := jsonIter.MarshalToString(&Calc1Result{
		Divider: b,
		Result:  result,
	})

	// log.Println("execution time : ", time.Since(timeNow).String())
	return jsonResult, nil
}
