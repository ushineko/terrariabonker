package service

import "github.com/ushineko/terrariabonker/internal/layout"

/*
What the package's own tests reach in that its callers do not.

Only the give-back hook: everything else about the caches is observable from
outside, and a path handed back to the user is not -- the call does nothing
unless the process is root, and the failure worth catching is nothing calling it
at all.
*/

// WatchGiveBack replaces the hand-back with a recorder and returns what it
// collects, restoring the real one when the test ends.
func WatchGiveBack(t interface{ Cleanup(func()) }) *[]string {
	was := giveBack
	t.Cleanup(func() { giveBack = was })
	var seen []string
	giveBack = func(path string) { seen = append(seen, path) }
	return &seen
}

// WatchRuntime makes the runtime lookup answer one string, restoring the real
// one when the test ends. Which runtime is mapped is a fact about the machine
// the test runs on, and on a developer's box it is always none.
func WatchRuntime(t interface{ Cleanup(func()) }, answer string) {
	was := detectRuntime
	t.Cleanup(func() { detectRuntime = was })
	detectRuntime = func(int) string { return answer }
}

// WatchEntry changes the entry the service selects, for the duration of a test.
func WatchEntry(t interface{ Cleanup(func()) }, change func(*layout.Entry)) {
	was := selectEntry
	t.Cleanup(func() { selectEntry = was })
	selectEntry = func(build, runtime string) (layout.Entry, layout.Support) {
		e, support := was(build, runtime)
		e = layout.Derive(e, change)
		return e, support
	}
}

// WorldNameSlot is worldNameSlot, for the test that it follows the entry.
func (s *Service) WorldNameSlot(e layout.Entry) (uint32, bool) { return s.worldNameSlot(e) }
