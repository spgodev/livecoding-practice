package slice

import "sort"

// OddDesc возвращает новый слайс, в котором из src удалены все чётные
// числа, а оставшиеся нечётные отсортированы по убыванию. Исходный слайс
// не изменяется. Для nil или пустого слайса возвращает пустой слайс.
// Ноль считается чётным и в результат не попадает.
func OddDesc(src []int) []int {
	// TODO: отфильтровать нечётные элементы и отсортировать по убыванию
	if len(src) == 0 {
		return []int{}
	}
	result := make([]int, 0, len(src))
	for _, v := range src {
		if v%2 != 0 {
			result = append(result, v)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i] > result[j]
	})

	return result
}
