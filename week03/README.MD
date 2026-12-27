# Week 3 - Concurrency in Go

## 1. Sequential, Channels and Mutex

Command:

```bash
go run .
```

Output:

```text
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
```

## 2. Race Detector

Command:

```bash
go run -race . -mode=racy
```

Output:

```text
go: -race requires cgo; enable cgo by setting CGO_ENABLED=1
```

## 3. Context Cancellation

Command:

```bash
go run . -mode=cancel
```

Output:

```text
counted before stop: true
error: context canceled
all workers exited: true
```

## Explanation

The producer closes the jobs channel after sending all books or when the context is canceled.
The coordinator closes the results channel after all workers finish.
The mutex protects the total++ operation from simultaneous access by multiple goroutines.
Workers stop when the jobs channel is closed and drained or when they receive a cancellation signal through ctx.Done().
All three counting methods produce the same result of 325 books.