package main

import (
	basic "github.com/iruvan/tdd-training/1-basic"
	"log"
)

func main() {
	log.Println("happy testing :)")

	result, err := basic.Calc1(5, 2)
	if err != nil {
		log.Fatalln(err)
	}

	log.Println(result)
}
