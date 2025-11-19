package main

import "fmt"

func slice2() {
	s := make([]int, 3, 5)
	fmt.Println("Slice awal:", s)
	fmt.Println("Panjang slice:", len(s))
	fmt.Println("Kapasitas slice:", cap(s))

	s = append(s, 10, 20)
	fmt.Println("Slice setelah append:", s)

	s2 := make([]int, 3)
	s3 := copy(s2, s)
	fmt.Println("Slice setelah copy:", s2)
	fmt.Println("Jumlah elemen yang disalin:", s3)

	angka := []int{1, 2, 3, 4, 5}
	s4 := angka[1:4]
	fmt.Println("Slice dari array angka:", s4)

}