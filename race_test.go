//go:build race

package grammar

// raceEnabled is whether the race detector is on, under which allocations
// can't be counted: sync.Pool drops some of what it's given, to find races.
const raceEnabled = true
