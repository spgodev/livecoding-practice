package slice

// ChunkSlice разбивает src на под-слайсы длиной не более size.
// Последний под-слайс может быть короче, если длина src не кратна size.
// Если size <= 0, возвращается nil.
// Для nil или пустого слайса возвращается nil.
func ChunkSlice(src []int, size int) [][]int {
	// TODO: реализовать разбиение слайса на части по size элементов\
	if len(src) == 0 || size <= 0 {
		return nil
	}

	chunks := make([][]int, 0, (len(src)+size-1)/size)

	for i := 0; i < len(src); i += size {
		end := i + size
		if end > len(src) {
			end = len(src)
		}
		chunks = append(chunks, src[i:end])
	}
	return chunks
}
