package wordlist

func Combine(left, right, separators []string, emit func(string)) {
	if len(separators) == 0 {
		separators = []string{""}
	}
	for _, first := range left {
		for _, second := range right {
			for _, separator := range separators {
				emit(first + separator + second)
			}
		}
	}
}
