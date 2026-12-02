package color

var Codes = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

var Distances = map[string]int{
	"r": 6,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func GetTotal(input []byte) int {
	total := 0
	start := 0
	for i := 0; i < len(input); i++ {
		val, ok := Codes[string(input[i])]
		if !ok {
			continue
		}
		end := val 
		if start == end {
			total += 6 
			start = end
			continue
		}
		if start < end {
			total += end - start
			start = end
			continue
		}
		if start > end {
			total += 6 - (start - end)
			start = end 
			continue
		}
	} 

	return total
}