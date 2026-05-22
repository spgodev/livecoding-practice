package slice

import "sort"

// HasDuplicates сообщает, содержит ли src хотя бы одну пару
// одинаковых элементов. Для nil или пустого слайса возвращает false.
func HasDuplicates(src []int) bool {
	// TODO: реализовать проверку на наличие дубликатов
	if len(src) == 0 {
		return false
	}
	cp := make([]int, len(src))
	copy(cp, src)
	sort.Ints(cp)
	for i := 1; i < len(cp); i++ {
		if cp[i] == cp[i-1] {
			return true
		}
	}
	return false
}
