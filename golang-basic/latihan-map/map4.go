package main

func getValue(m map[string]int, key string) (int, bool) {
	value, ok := m[key]
	return value, ok
}