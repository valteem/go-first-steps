package flag1

import "fmt"

var Hello string

func init() {
	Hello = "Hello 1"
	fmt.Printf("initializing flag1\n")
}
