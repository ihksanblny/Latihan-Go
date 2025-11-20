package main

import (
	"fmt"
	"sort"
)


func MapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func MapValues(m map[string]string) []string {
	orderedKeys := MapKeys(m)
	values := make([]string, 0, len(orderedKeys))
	for _, key := range orderedKeys {
		values = append(values, m[key])
	}
	return values
}

func PrintStudentMap() {
	student := map[string]string{
		"Name":    "Budi",
		"NIM":     "987654321",
		"Major":   "Computer Science",
		"Address": "Jakarta",
	}
	fmt.Println("Keys: ", MapKeys(student))
	fmt.Println("Values: ", MapValues(student))
}