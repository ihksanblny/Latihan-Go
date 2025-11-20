package main

import "fmt"

func map_2() {
	mahasiswa := map[string]string{
		"Ihksan": "2218070",
		"Dandy":  "2218067",
		"Zul":    "2218090",
		"Hakim":  "2218092",
	}
	for name , nim := range mahasiswa {
		fmt.Println("Nama : ", name, "NIM : ", nim)
	}
}