package main

import "fmt"

func main() {
	var angka [3]int = [3]int{10, 20, 30}
	fmt.Println("Isi array angka:", angka)
	fmt.Println("Angka Pertama : ", angka[0])
	angka[1] = 45
	fmt.Println("Index ke 1 diubah menjadi : ", angka[1])
	fmt.Println("Panjang array : ", len(angka))

	fmt.Println("ini adalah array : ")

	for index, value := range angka {
		fmt.Println("Isi index ke :", index, "=", value)
	}

	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{4, 5, 6}

	fmt.Println("arr1 == arr2 :", arr1 == arr2)
	fmt.Println("arr1 != arr2 :", arr1 != arr2)

}
