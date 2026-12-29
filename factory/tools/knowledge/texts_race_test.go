// card: C3-6, L-671VOP
//go:build race

package knowledge

// The loop under it is one thread with no state between texts, so more texts give the race detector nothing and hold every
// merge on CI; the plain runs keep all of them.
const redactedTexts = 500
