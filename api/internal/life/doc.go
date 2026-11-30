// Package life holds the pure domain of memento-mori: the date maths that
// turns a birthdate and a target age into a grid of weeks lived and weeks
// remaining.
//
// It has no HTTP, no storage and no clock of its own. Callers pass "now" in,
// which keeps every result deterministic and easy to test.
package life
