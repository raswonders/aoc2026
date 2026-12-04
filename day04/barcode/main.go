package barcode

// create all permutations
// assign best score to a given permutation
// sort permutations with ASC score

const colors = []byte{'r', 'o', 'y', 'b', 'v'} 

type Score struct {
	Code []byte
	Score int
}


func Chart() []Score {
	result := []Score{}
	for i := 0; i < 10; i++ {
		for c := range colors {
			
			result = append(result, Score{})
		} 
	}
}

