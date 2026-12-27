package main

import (
	"fmt"
	"sync"
)

func withoutWaitGroup() {
	for i := 1; i <= 5; i++ {
		go func(n int) {
			fmt.Println("hello", n)
		}(i)
	}
}

func withWaitGroup() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)

		go func(n int) {
			defer wg.Done()
			fmt.Println("hello", n)
		}(i)
	}

	wg.Wait()
}
func predict() {
	ch := make(chan int, 2)

	ch <- 10
	ch <- 20

	close(ch)

	for v := range ch {
		fmt.Print(v, " ")
	}

	v, ok := <-ch
	fmt.Println(v, ok)
}

//10 20 0 false

func bufferedChannel() {
	ch := make(chan string, 1)

	ch <- "ping"

	fmt.Println(<-ch)
}
func goroutineChannel() {
	ch := make(chan string)

	go func() {
		ch <- "ping"
	}()

	fmt.Println(<-ch)
}
func squares(nums []int) []int {
	res := make([]int, len(nums))

	var wg sync.WaitGroup

	for i, num := range nums {
		wg.Add(1)

		go func(i, num int) {
			defer wg.Done()

			res[i] = num * num
		}(i, num)
	}

	wg.Wait()

	return res
}
func main() {
	fmt.Println("B1 - WaitGroup")
	withWaitGroup()

	fmt.Println("\nB2 - Predict")
	predict()

	fmt.Println("\nB3 - Fix Deadlock")
	bufferedChannel()
	goroutineChannel()

	fmt.Println("\nB4 - Results in order")
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println(squares(nums))
}
