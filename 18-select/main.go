package main

import (
	"fmt"
	"time"
)

func main() {
	intCh := make(chan int)
	strCh := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		intCh <- 1
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		strCh <- "Hi"
	}()

	time.Sleep(100 * time.Millisecond)

	select {
	case number := <-intCh:
		fmt.Println("intCh:", number)
	case str := <-strCh:
		fmt.Println("strCh:", str)
	default:
		fmt.Println("Никакой канал не успел")
	}
}
