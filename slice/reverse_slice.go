package slice

// ReverseSlice возвращает новый слайс, в котором элементы src
// расположены в обратном порядке. Исходный слайс не изменяется.
// Для nil или пустого слайса ожидается пустой результат.
func ReverseSlice(src []int) []int {
	// TODO: реализовать обход слайса в обратном порядке
	result := make([]int, len(src))
	copy(result, src)
	if len(src) == 0 {
		return result
	}
	n := len(src)
	for i := 0; i < n/2; i++ {
		result[i], result[n-1-i] = result[n-1-i], result[i]
	}
	// for i := len(src) - 1; i >= 0; i-- {
	//		result = append(result, src[i])
	return result
}
