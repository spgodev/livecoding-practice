package mapslice

// WordFrequency возвращает словарь, где ключ — слово из words, а значение —
// количество его вхождений. Сравнение слов регистрозависимое, слова не
// нормализуются. Для nil или пустого слайса возвращает пустой (не nil)
// map.
func WordFrequency(words []string) map[string]int {
	// TODO: реализовать через map[string]int, проходя по слайсу words
	result := make(map[string]int)
	if len(words) == 0 {
		return result
	}
	for _, word := range words {
		result[word]++
	}
	return result
}
