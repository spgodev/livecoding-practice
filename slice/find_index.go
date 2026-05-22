package slice

// FindIndex возвращает индекс первого вхождения target в src.
// Если target в слайсе не найден, возвращает -1.
func FindIndex(src []int, target int) int {
	// TODO: реализовать поиск первого вхождения
	if len(src) == 0 {
		return -1
	}
	for i := 0; i < len(src); i++ {
		if src[i] == target {
			return i
		}
	}
	return -1
}
