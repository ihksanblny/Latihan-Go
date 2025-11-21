package main

func Invert(m map[string]int) map[int] []string {
	invertedMap := make(map[int] []string)
	for key, value := range m {
		invertedMap[value] = append(invertedMap[value], key)
	}
	return invertedMap
}