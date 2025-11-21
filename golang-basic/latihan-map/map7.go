package main

func HasDuplicate(items []string) bool {
	s := make(map[string]bool)
	for _, item := range items {
		if s[item] {
			return true
		}
		s[item] = true
	}
	return false
}

func DuplicateMap(items []string) map[string]int {
	dupMap := make(map[string]int, len(items))
	for _, item := range items {
		dupMap[item]++
	}
	return dupMap
}