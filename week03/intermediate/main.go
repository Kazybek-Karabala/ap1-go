package main

import (
	"errors"
	"flag"
	"fmt"
	"sync"
	"time"

	"batchapp/batch"
)

func predictSelect() {
	jobs := make(chan int, 1)

	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}
func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case value, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed")
		}
		return value, nil

	case <-time.After(d):
		return "", errors.New("timeout")
	}
}
func testTimeout() {
	ch := make(chan string, 1)

	ch <- "Hello"

	value, err := firstOrTimeout(ch, time.Second)
	fmt.Println("Received:", value, err)

	value, err = firstOrTimeout(ch, 100*time.Millisecond)
	fmt.Println("Timeout:", value, err)
}
func appendRacy(books []batch.Book) []string {
	var titles []string
	var wg sync.WaitGroup

	for _, book := range books {
		wg.Add(1)

		go func(b batch.Book) {
			defer wg.Done()

			titles = append(titles, b.Title)
		}(book)
	}

	wg.Wait()

	return titles
}
func appendSafe(books []batch.Book) []string {
	var titles []string
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, book := range books {
		wg.Add(1)

		go func(b batch.Book) {
			defer wg.Done()

			mu.Lock()
			titles = append(titles, b.Title)
			mu.Unlock()
		}(book)
	}

	wg.Wait()

	return titles
}
func countByYear(books []batch.Book, workers int) <-chan int {
	jobs := make(chan batch.Book)
	results := make(chan int)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for book := range jobs {
				if book.Year > 2000 {
					results <- book.Year
				}
			}
		}()
	}

	go func() {
		for _, book := range books {
			jobs <- book
		}

		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
func main() {
	mode := flag.String("mode", "all", "all or racy")
	flag.Parse()

	books := batch.Generate(1000)

	if *mode == "racy" {
		titles := appendRacy(books)
		fmt.Println("Racy titles:", len(titles))
		return
	}

	fmt.Println("I1 - Predict Select")
	predictSelect()

	fmt.Println("\nI2 - Timeout")
	testTimeout()

	fmt.Println("\nI3 - Safe Append")
	titles := appendSafe(books)
	fmt.Println("Total titles:", len(titles))

	fmt.Println("\nI4 - Count by Year")

	results := countByYear(books, 4)
	counts := make(map[int]int)

	for year := range results {
		counts[year]++
	}

	total := 0

	for year := 2001; year <= 2025; year++ {
		fmt.Println(year, ":", counts[year])
		total += counts[year]
	}

	fmt.Println("Total books:", total)
}
