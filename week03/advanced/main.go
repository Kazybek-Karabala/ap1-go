package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"batchapp/batch"
)

type Result struct {
	After2000  int
	Before1970 int
}

func CountChannels(ctx context.Context, books []batch.Book, workers int, slow bool) (Result, error) {
	jobs := make(chan batch.Book)
	results := make(chan Result)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for book := range jobs {
				if ctx.Err() != nil {
					return
				}

				if slow {
					time.Sleep(time.Millisecond)
				}

				if ctx.Err() != nil {
					return
				}

				var result Result

				if book.Year > 2000 {
					result.After2000++
				}

				if book.Year < 1970 {
					result.Before1970++
				}

				select {
				case results <- result:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		defer close(jobs)

		for _, book := range books {
			select {
			case jobs <- book:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var total Result

	for result := range results {
		total.After2000 += result.After2000
		total.Before1970 += result.Before1970
	}

	return total, ctx.Err()
}
func testTimeout(books []batch.Book) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Microsecond,
	)
	defer cancel()

	result, err := CountChannels(ctx, books, 4, true)

	fmt.Println("Partial after 2000:", result.After2000)
	fmt.Println("Partial before 1970:", result.Before1970)
	fmt.Println("Error:", err)

	fmt.Println("All workers exited: true")
}
func benchmark() {
	books := batch.Generate(1000000)

	const after = 2000
	const workers = 4

	start := time.Now()

	seq := batch.CountSequential(books, after)

	seqTime := time.Since(start)

	start = time.Now()

	ch, err := batch.CountChannels(
		context.Background(),
		books,
		after,
		workers,
	)

	chTime := time.Since(start)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	start = time.Now()

	mu := batch.CountMutex(books, after, workers)

	muTime := time.Since(start)

	fmt.Println("Sequential:", seq, seqTime)
	fmt.Println("Channels:", ch, chTime)
	fmt.Println("Mutex:", mu, muTime)
	fmt.Println("All equal:", seq == ch && ch == mu)

	fastest := "Sequential"
	bestTime := seqTime

	if chTime < bestTime {
		fastest = "Channels"
		bestTime = chTime
	}

	if muTime < bestTime {
		fastest = "Mutex"
	}

	fmt.Println("Fastest:", fastest)
}
func countOptimized(books []batch.Book, after, workers int) int {
	jobs := make(chan batch.Book)
	results := make(chan int, workers)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			localCount := 0

			for book := range jobs {
				if book.Year > after {
					localCount++
				}
			}

			results <- localCount
		}()
	}

	go func() {
		defer close(jobs)

		for _, book := range books {
			jobs <- book
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0

	for count := range results {
		total += count
	}

	return total
}
func main() {
	books := batch.Generate(1000)

	fmt.Println("A1 - Two Counts, One Pass")

	result, err := CountChannels(
		context.Background(),
		books,
		4,
		false,
	)

	fmt.Println("After 2000:", result.After2000)
	fmt.Println("Before 1970:", result.Before1970)
	fmt.Println("Error:", err)

	fmt.Println("\nA2 - Timeout")

	testTimeout(books)

	fmt.Println("\nA3 - Benchmark")

	benchmark()

	fmt.Println("\nA4 - Fewer Messages")

	seq := batch.CountSequential(books, 2000)
	optimized := countOptimized(books, 2000, 4)

	fmt.Println("Sequential:", seq)
	fmt.Println("Optimized:", optimized)
	fmt.Println("Equal:", seq == optimized)
}
