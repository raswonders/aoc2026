package color

var Codes = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var Distances = map[byte]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

const ring = 6

func GetTotal(input []byte) int {
	total := 0
	start := 0
	for i := 0; i < len(input); i++ {
		val, ok := Codes[input[i]]
		if !ok {
			continue
		}
		end := val
		delta := (end - start + ring) % ring
		if delta == 0 {
			delta = ring
		}
		total += delta
		start = end
	}

	return total
}
