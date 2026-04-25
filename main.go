package main

import "fmt"

func main() {
	in := make(chan string)
	out := make(chan string)

	go func() {
		for elem := range in {
			if elem == "ping" {
				out <- "pong"
			}
		}

		fmt.Println("Done processing messages")
	}()
	in <- "ping"
	close(in)

	fmt.Println("Waiting for message...")
	msg := <-out
	fmt.Println(msg)
}
