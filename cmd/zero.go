package cmd

import (
	"fmt"
	"strconv"
)

func Add(first string, second string) (e error, result string) {
	num1, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return fmt.Errorf("Error: First value is invalid"), ""
	}
	num2, err := strconv.ParseFloat(second, 64)
	if err != nil {
		return fmt.Errorf("Error: Second value is invalid"), ""

	}
	return nil, fmt.Sprintf("%f", num1+num2)
}

func Subtract(from string, subtract string) (e error, result string) {
	num1, err := strconv.ParseFloat(from, 64)
	if err != nil {
		return fmt.Errorf("Error: First value is invalid"), ""
	}
	num2, err := strconv.ParseFloat(subtract, 64)
	if err != nil {
		return fmt.Errorf("Error: Second value is invalid"), ""
	}
	return nil, fmt.Sprintf("%f", num1-num2)
}

func Multiply(first string, second string, shouldRoundUp bool) (e error, result string) {
	num1, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return fmt.Errorf("Error: First value is invalid"), ""
	}
	num2, err := strconv.ParseFloat(second, 64)
	if err != nil {
		return fmt.Errorf("Error: Second value is invalid"), ""
	}
	if shouldRoundUp {
		return nil, fmt.Sprintf("%.2f", num1*num2)
	}
	return nil, fmt.Sprintf("%f", num1*num2)
}
