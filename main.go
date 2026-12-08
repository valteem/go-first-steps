package main

import (
	"fmt"
	"log"

	"first.step/flag1"
	"first.step/flag2"
	"first.step/squares"
)

var hello = "Hello World"

type H1 struct {
	msg string
}

func New(msg string) H1 {
	return H1{msg: msg}
}

func (h H1) String() string {
	return h.msg
}

func (h *H1) Change(msg string) {
	h.msg = msg
}

func main() {
	_, err := fmt.Printf("%q\n", hello)
	if err != nil {
		log.Fatalf("failed to print message: %s", err)
	}

	h := New("hello again!")
	_, err = fmt.Printf("%q\n", h)
	if err != nil {
		log.Fatalf("failed to print object: %s", err)
	}

	h.Change("bye bye")
	_, err = fmt.Printf("%q\n", h)
	if err != nil {
		log.Fatalf("failed to print object: %s", err)
	}

	i := 5
	fmt.Printf("square of %d is %d\n", i, squares.Squares(i))

	fmt.Printf("%q\n", flag1.Hello)
	fmt.Printf("%q\n", flag2.Hello)
}
