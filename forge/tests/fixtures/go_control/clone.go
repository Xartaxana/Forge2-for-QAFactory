// card: C1-9
package control

// SumA and SumB are the same token for token, just above the 100 tokens of dupl -t 100 (a raised -t silences it).
func SumA(xs []int) int {
	total := 0
	for _, x := range xs {
		if x > 1 {
			total += x
		}
		if x > 2 {
			total += x
		}
		if x > 3 {
			total += x
		}
		if x > 4 {
			total += x
		}
		if x > 5 {
			total += x
		}
		if x > 6 {
			total += x
		}
		if x > 7 {
			total += x
		}
		if x > 8 {
			total += x
		}
		if x > 9 {
			total += x
		}
		if x > 10 {
			total += x
		}
	}
	return total
}

func SumB(xs []int) int {
	total := 0
	for _, x := range xs {
		if x > 1 {
			total += x
		}
		if x > 2 {
			total += x
		}
		if x > 3 {
			total += x
		}
		if x > 4 {
			total += x
		}
		if x > 5 {
			total += x
		}
		if x > 6 {
			total += x
		}
		if x > 7 {
			total += x
		}
		if x > 8 {
			total += x
		}
		if x > 9 {
			total += x
		}
		if x > 10 {
			total += x
		}
	}
	return total
}
