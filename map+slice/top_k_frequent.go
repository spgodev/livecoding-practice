package mapslice

import "sort"

// TopKFrequent возвращает k самых часто встречающихся элементов из src.
// Порядок элементов в результате — по убыванию частоты. При равной частоте
// порядок не специфицирован. Если k <= 0 или src пуст — возвращает пустой
// слайс. Если уникальных элементов меньше k — возвращает все уникальные.
func TopKFrequent(src []int, k int) []int {
	// TODO: реализовать через map[int]int для подсчёта частот и слайс для результата
	if len(src) == 0 || k <= 0 {
		return []int{}
	}
	freq := make(map[int]int)
	for _, v := range src {
		freq[v]++
	}

	unique := make([]int, 0, len(freq))
	for v := range freq {
		unique = append(unique, v)
	}

	sort.Slice(unique, func(i, j int) bool {
		return freq[unique[i]] > freq[unique[j]]
	})
	if k > len(unique) {
		k = len(unique)
	}

	return unique[:k]
}
