package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	basic()
	chann()
	chanm()
	tsync()
}

func basic() {
	i := 1
	go func() {
		fmt.Printf("hello from goroutine #%d\n", i)
	}()
	time.Sleep(1 * time.Second)
}

func chann() {
	ch := make(chan struct{}, 1)
	i := 1
	ch <- struct{}{}
	go func() {
		fmt.Printf("hello from goroutine #%d\n", i)
		<-ch
	}()
	ch <- struct{}{}
}

func chanm() {
	ch := make(chan struct{}, 5)
	for i := range 5 {
		ch <- struct{}{}
		go func() {
			fmt.Printf("hello (ch) from goroutine #%d\n", i)
			<-ch
		}()
	}
	for range 5 {
		ch <- struct{}{}
	}
}

func tsync() {
	wg := sync.WaitGroup{}
	wg.Add(5)
	for i := range 5 {
		go func() {
			fmt.Printf("hello (wg) from goroutine #%d\n", i)
			wg.Done()
		}()
	}
	wg.Wait()
}
