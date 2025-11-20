package main

import "fmt"

func map_1() {
	mahasiswa := map[string]string{
		"Nama":  "Andi",
		"NIM":   "123456789",	
	}
	fmt.Println(mahasiswa["Nama"])
	fmt.Println(mahasiswa["NIM"])

	mahasiswa["Jurusan"] = "Informatika"
	fmt.Println(mahasiswa["Jurusan"])
}