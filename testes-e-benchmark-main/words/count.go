package words

import "strings"

// Count conta o total de palavras em uma determinada string
// Se passado o parâmetro 'w', o contador irá ignorar todas as
// palavras que sejam diferentes de 'w'.
func Count(s, w string) int {
	words := strings.Split(s, " ")
	if w != "" {
		return filter(words, w)
	}

	var total int
	for _, word := range words {
		if word == "" {
			continue
		}

		total++
	}

	return total
}

// filter percorre um slice de palavras contando somente as
// que forem iguais a palavra passada no parâmetro 'w'
func filter(words []string, w string) (total int) {
	for _, word := range words {
		if word == w {
			total++
		}
	}

	return
}
