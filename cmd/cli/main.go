package main

import (
	"fmt"
	"time"
	bucket "token-bucket"
)

func main() {

	bucket := bucket.NewBucket(5, 1)

	//sumulate burst of 10 requests
	fmt.Println("----- BURST TEST (10 requests) ------")
	for i := 1; i <= 10; i++ {
		if bucket.Allow() {
			fmt.Printf("Request %d: Allowed\n", i)
		} else {
			fmt.Printf("Request %d Denied\n", i)
		}
	}

	fmt.Println("\n----------Waiting 2 Seconds (Expect 2 tokens refilled) ------")
	time.Sleep(2 * time.Second)

	for i := 1; i <= 3; i++ {
		if bucket.Allow() {
			fmt.Printf("Request %d Allowed\n", i)
		} else {
			fmt.Printf("Request %d Denied\n", i)
		}
	}

}
