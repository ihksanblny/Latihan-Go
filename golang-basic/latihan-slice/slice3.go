package main

import (
	"fmt"
)

func modifyElem(s []int) {
	// Mengubah elemen pertama
	s[0] = 99
}

func reassign(s []int) {
	// Append ke slice (ini TIDAK mengubah slice caller kalau kapasitas penuh)
	s = append(s, 5)
	fmt.Println("Inside reassign:", s)
}

func reassignWithCapacity(s []int) {
	// Ini versi dengan kapasitas besar → mutasi header bisa terlihat di luar
	s = append(s, 5)
	fmt.Println("Inside reassignWithCapacity:", s)
}

func modify() {

	// ----------------------------
	// CASE 1: Mutasi elemen
	// ----------------------------
	a := []int{1, 2, 3}
	modifyElem(a)
	fmt.Println("After modifyElem:", a) // [99 2 3]

	// ----------------------------
	// CASE 2: Reassign slice (append)
	// ----------------------------
	b := []int{10, 20, 30}
	fmt.Println("\nBefore reassign:", b)

	reassign(b)

	fmt.Println("After reassign:", b) // tetap [10 20 30]

	// ----------------------------
	// CASE 3: Append tapi kapasitas cukup → terlihat efeknya
	// ----------------------------
	c := make([]int, 3, 10) // len=3 cap=10
	c[0], c[1], c[2] = 7, 8, 9

	fmt.Printf("ptr=%p len=%d cap=%d\n", c, len(c), cap(c))

	fmt.Println("\nBefore reassignWithCapacity:", c)

	reassignWithCapacity(c)

	fmt.Println("After reassignWithCapacity:", c) 
	// efek terlihat karena masih dalam underlying array (cap cukup besar)
}
