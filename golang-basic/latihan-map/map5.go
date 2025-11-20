package main

import "fmt"

func deleteElement() {
	wordmap := map[string]string{
		"first":  "Hello",
		"second": "World",
		"third":  "Golang",
		"fourth": "Programming",
		"fifth":  "Language",
	}
	fmt.Println("Before delete:", wordmap)
	delete(wordmap, "third")
	delete(wordmap, "fifth")
	fmt.Println("After delete:", wordmap)
}