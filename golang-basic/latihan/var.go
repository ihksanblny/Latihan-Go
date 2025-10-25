package main

import (
	"fmt"
	"strings"
)

func latihan() {
	text := "Belajar Variabel di Golang"

	fmt.Println("Lowercase:", strings.ToLower(text))
	fmt.Println("Uppercase:", strings.ToUpper(text))
	fmt.Println("Jumlah karakter:", len(text))
	fmt.Println("Apakah mengandung 'Golang'?", strings.Contains(text, "Golang"))
	fmt.Println("Apakah berawalan dengan Variabel?", strings.HasPrefix(text, "Variabel"))

	parts := strings.Split("golang,python,java", ",")
	fmt.Println("Split string:", parts)

	newText := strings.ReplaceAll(text, "Golang", "Go")
	fmt.Println("Replace string:", newText)

}