package flag2

import "fmt"

var Hello string

func init() {
	Hello = "Hello 2"
	fmt.Printf("initializing flag2\n")
}
