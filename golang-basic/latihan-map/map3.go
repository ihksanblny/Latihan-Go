package main

import "fmt"

func frequencyCount() {
	f := []string{"a", "b", "a", "c", "b"}
	frequency := make(map[string]int)
	for _, v := range f {
		frequency[v]++
	}
	for key, value := range frequency {
		fmt.Println("Element:", key, "Frequency:", value)
	}

	fmt.Println(len(f), cap(f))
}