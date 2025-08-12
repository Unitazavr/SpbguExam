package main

import (
	"reflect"
	"sort"
	"testing"
)

// TestQuickSort_Ints Тестирует работу алгоритма с числами
func TestQuickSort_Ints(t *testing.T) {
	data := []int{5, 3, 8, -4, 1, 2, -20, 0}
	expected := make([]int, 0)
	copy(expected, data)
	sort.Ints(expected)
	result := QuickSort(data, func(a, b int) bool { return a < b })

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ints: expected %v, got %v", expected, result)
	}
	t.Log(result)

}

// TestQuickSort_Strings Тестирует работу алгоритма со строками
func TestQuickSort_Strings(t *testing.T) {
	data := []string{"pear", "apple", "orange", "banana"}
	expected := make([]string, 0)
	copy(expected, data)
	sort.Strings(expected)

	result := QuickSort(data, func(a, b string) bool { return a < b })

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Strings: expected %v, got %v", expected, result)
	}
	t.Log(result)

}

// TestQuickSort_Floats Тестирует работу алгоритма с вещественными числами
func TestQuickSort_Floats(t *testing.T) {
	data := []float64{3.1, 1.4, 2.7, 0.5}
	expected := make([]float64, 0)
	copy(expected, data)
	sort.Float64s(expected)

	result := QuickSort(data, func(a, b float64) bool { return a < b })

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Floats: expected %v, got %v", expected, result)
	}
	t.Log(result)

}

// TestQuickSort_CustomStruct Тестирует работу алгоритма с особыми структурами. В данном случае - студенты.
// Сортировка происходит по возрасту
func TestQuickSort_CustomStruct(t *testing.T) {
	type Student struct {
		Name string
		Age  int
	}

	data := []Student{
		{"Алиса", 30},
		{"Ваня", 25},
		{"Света", 35},
	}

	expected := []Student{
		{"Ваня", 25},
		{"Алиса", 30},
		{"Света", 35},
	}

	result := QuickSort(data, func(a, b Student) bool { return a.Age < b.Age })

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Structs: expected %v, got %v", expected, result)
	}
	t.Log(result)

}

// TestQuickSort_CustomStruct Тестирует работу алгоритма с пустым массивом
func TestQuickSort_EmptySlice(t *testing.T) {
	data := []int{}
	expected := []int{}

	result := QuickSort(data, func(a, b int) bool { return a < b })

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Empty slice: expected %v, got %v", expected, result)
	}
	t.Log(result)
}
