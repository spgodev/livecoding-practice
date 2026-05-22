package slice

// MergeSorted сливает два уже отсортированных по возрастанию слайса a и b
// в один отсортированный слайс, содержащий все элементы обоих.
// Предусловие: a и b отсортированы по возрастанию (внутри не проверяется).
// Ожидается работа за O(len(a)+len(b)) без вызова sort.
func MergeSorted(a, b []int) []int {
	// TODO: реализовать слияние двух отсортированных слайсов
	i, j := 0, 0
	result := make([]int, 0, len(a)+len(b))
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}
