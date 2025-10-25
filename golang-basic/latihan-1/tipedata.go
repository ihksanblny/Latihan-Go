package main

import "fmt"

func main() {
	var u8 int8 = 127
	var u16 uint16 = 32767
	var u32 uint32 = 2147483647
	var u64 uint64 = 9223372036854775807

	var f32 float32 = 3.402823e+38
	var f64 float64 = 1.7976931348623157e+308

	fmt.Println("Nilai int8 :", u8)
	fmt.Println("Nilai uint16 :", u16)
	fmt.Println("Nilai uint32 :", u32)
	fmt.Println("Nilai uint64 :", u64)
	fmt.Println("Nilai float32 :", f32)
	fmt.Println("Nilai float64 :", f64)

}