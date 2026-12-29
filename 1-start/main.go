package main

import "fmt"

func main() {
	const USD_EUR float64 = 0.9409
	const USD_RUB float64 = 82.08
	const EUR_RUB = USD_RUB / USD_EUR

	fmt.Println(EUR_RUB)
}
