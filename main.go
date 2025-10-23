package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func cooking(food string, c chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	timeOutput := 1000 + 900*rand.IntN(10)
	time.Sleep(time.Duration(timeOutput) * time.Millisecond)
	c <- food
}

func main() {
	var wg sync.WaitGroup
	foods := []string{"nasi goreng", "mie goreng", "sate ayam", "bakso"}
	c := make(chan string, len(foods))

	for _, food := range foods {
		wg.Add(1)
		go cooking(food, c, &wg)
		wg.Wait()
		fmt.Println("makanan matang: ", <-c)
	}
}
