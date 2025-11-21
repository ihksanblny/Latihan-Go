package main

import "fmt"

func main() {
	fmt.Println(HasDuplicate([]string{"apple", "banana", "orange", "watermelon"}))
	fmt.Println(DuplicateMap([]string{"cat", "dog", "cat", "bird", "dog", "dog"}))
	// value, ok := getValue(map[string]int{"a":10, "b": 20}, "a")
	// fmt.Println(value, ok)
}