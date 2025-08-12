package main

import (
	"fmt"
)

func main() {
	// Сортировка чисел
	numbers := []int{9, 1, 5, 3, 7, 2, 8, 4, 6, 0}
	sorted := QuickSort(numbers, func(a, b int) bool {
		return a < b
	})
	fmt.Println("Ints:", sorted)
	// Сортировка строк
	words := []string{"pear", "apple", "orange", "banana"}
	sortedStrings := QuickSort(words, func(a, b string) bool {
		return a < b
	})
	fmt.Println("Strings:", sortedStrings)
}
