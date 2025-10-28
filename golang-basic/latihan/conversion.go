package main

import (
	"fmt"
	"strconv"
)

func conversion() {
	var a int = 65
	var b float64 = float64(a)

	fmt.Println("Nilai a (int):", a)
	fmt.Println("Nilai b (float64):", b)
}

func conversion1 () {
	var score int = 90
	var text string = strconv.Itoa(score)

	fmt.Println("Nilai score (int):", score)
	fmt.Println("Nilai text (string):", text)
}

func parsing1() {
	var text string = "123"
	number, err := strconv.Atoi(text)

	if err != nil {
		fmt.Println("Error parsing string to int:", err.Error())
	} else {
		fmt.Println("Nilai angka (int):", number)
	}
}

func parsingbool() {
	// parsing bool to string
	truth := true
	str := strconv.FormatBool(truth)
	fmt.Println("Nilai str (string):", str)

	// parsing string to bool
	val, _ := strconv.ParseBool("false")
	fmt.Println("Nilai val (bool):", val)
}