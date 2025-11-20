package main

import "fmt"

func slice() {
	arr := [6]int{10, 20, 30, 40, 50, 60}

	slice1 := arr[:] // Membuat slice dari seluruh array
	fmt.Println("Slice dari seluruh array:", slice1)

	slice2 := arr[:3] // Membuat slice dari indeks 0 hingga 2
	fmt.Println("Slice dari in	deks 0 hingga 2:", slice2)

	slice3 := arr[2:] // Membuat slice dari indeks 2 hingga akhir
	fmt.Println("Slice dari indeks 2 hingga akhir:", slice3)

	slice4 := arr[1:5] // Membuat slice dari indeks 1 hingga 4
	fmt.Println("Slice dari indeks 1 hingga 4:", slice4)
}