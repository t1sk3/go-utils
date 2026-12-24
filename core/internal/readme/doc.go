// Package readme compiles the Go code shown in the repository's README.md.
//
// Every ```go block of the README is copied into snippets_test.go, where it is
// type-checked by go vet and go test. TestSnippetsMatchREADME fails when a block in the
// README no longer appears there, so README code cannot drift from code that compiles.
// The package has no API of its own.
package readme
