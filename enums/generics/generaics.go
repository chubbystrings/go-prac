package generics


type Number interface {
	int | float32 | float64
}

func Sum[T Number](numbers ...T) T {

	var total T

	for _, number := range numbers {
		total += number
	}

	return total
}