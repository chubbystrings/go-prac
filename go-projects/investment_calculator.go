package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5
	var investment float64
	expectedReturns := 5.5
	var years float64 = 10

	fmt.Print("Investment: ")
	fmt.Scan(&investment)



	futureValue := investment * math.Pow(1+expectedReturns / 100, years)
	futureRealValue := futureValue * math.Pow(1+expectedReturns / 100, inflationRate)

	fmt.Println(futureValue)
	fmt.Println(futureRealValue)
}