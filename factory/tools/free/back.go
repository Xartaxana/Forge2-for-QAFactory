// card: L-698CWD

// This file is the return after the check. Nothing goes back yet: node A4 of the story road writes it.
package free

// checkReturn hands the step that a checker's findings go back to, before row i is handed.
func (r *runner) checkReturn(int, []Row) error { return nil }

// afterCheck is the position after the gate of a returned step; false: this gate ends no return.
func (r *runner) afterCheck([]Row) (pos, bool) { return pos{}, false }
