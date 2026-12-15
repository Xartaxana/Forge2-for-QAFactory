// card: C1-9
package control

// Deep scores 16 on cognitive complexity, one above the go_cognitive limit of 15 in forge/budgets.json.
func Deep(a, b, c, d, e, f bool) int {
	n := 0
	if a {
		if b {
			if c {
				if d {
					if e {
						n++
					}
				}
			}
		}
	}
	if f {
		n++
	}
	return n
}
