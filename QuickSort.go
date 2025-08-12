package main

import "sync"

// QuickSort — параллельная быстрая сортировка
// T — тип элементов
// less — функция сравнения: less(a, b) == true, если a < b
// Параллельность реализована через горутины, встроенные в GoLang.
func QuickSort[T any](arr []T, less func(a, b T) bool) []T {
	// создаём копию массива, чтобы не менять оригинал
	result := make([]T, len(arr))
	copy(result, arr)

	var wg sync.WaitGroup
	parallelQuickSort(result, less, &wg)
	wg.Wait()

	return result
}

func parallelQuickSort[T any](arr []T, less func(a, b T) bool, wg *sync.WaitGroup) {
	if len(arr) <= 1 {
		return
	}

	pivot := arr[len(arr)/2]
	left := 0
	right := len(arr) - 1

	for left <= right {
		for less(arr[left], pivot) {
			left++
		}
		for less(pivot, arr[right]) {
			right--
		}
		if left <= right {
			arr[left], arr[right] = arr[right], arr[left]
			left++
			right--
		}
	}

	// Рекурсивно сортируем части
	if right > 0 {
		wg.Add(1)
		go func() { //Здесь мы параллельно отправляем горутину с ЛЕВОЙ от pivot-a частью массиа
			defer wg.Done()
			parallelQuickSort(arr[:right+1], less, wg)
		}()
	}
	if left < len(arr) {
		wg.Add(1)
		go func() { //А тут мы параллельно отправляем горутину с ПРАВОЙ от pivot-a частью массиа
			defer wg.Done()
			parallelQuickSort(arr[left:], less, wg)
		}()
	}
}
