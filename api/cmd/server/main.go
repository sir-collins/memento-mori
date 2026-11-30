// Command server runs the memento-mori HTTP API.
//
// For now it only proves the module builds and runs. The HTTP routes arrive
// in Project 2.
package main

import "fmt"

// main stays thin on purpose: it wires packages together and starts things.
// The real logic lives in importable packages under internal/, where tests
// can reach it directly.
func main() {
	fmt.Println("memento-mori api: not serving yet")
}
