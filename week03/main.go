package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

func countRacy(books []batch.Book, after, workers int) int {
	var wg sync.WaitGroup
	total := 0

	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))

		wg.Add(1)

		go func(part []batch.Book) {
			defer wg.Done()

			for _, book := range part {
				if book.Year > after {
					total++
				}
			}
		}(books[start:end])
	}

	wg.Wait()

	return total
}

func main() {
	mode := flag.String("mode", "all", "all, racy or cancel")
	flag.Parse()

	books := batch.Generate(1000)
	const after = 2000

	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, after, 4))

	case "cancel":
		before := runtime.NumGoroutine()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		n, err := batch.CountChannels(ctx, books, after, 4)

		time.Sleep(10 * time.Millisecond)

		fmt.Println("counted before stop:", n <= 325)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	default:
		seq := batch.CountSequential(books, after)
		ch, err := batch.CountChannels(context.Background(), books, after, 4)
		mu := batch.CountMutex(books, after, 4)

		fmt.Println("sequential:", seq)
		fmt.Println("channels:  ", ch, err)
		fmt.Println("mutex:     ", mu)
		fmt.Println("all equal: ", seq == ch && ch == mu)
	}
}
