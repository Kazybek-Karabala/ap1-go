package main

import (
	"catalogapp/catalog"
	"fmt"
)

type Member struct {
	ID    int
	Name  string
	Email string
}

func basic1() {
	fmt.Println("B1. Struct")

	member1 := Member{
		ID:    1,
		Name:  "Kazybek",
		Email: "kazybek@example.com",
	}

	var member2 Member

	member2.ID = 2
	member2.Name = "Daniyar"
	member2.Email = "daniyar@example.com"

	fmt.Printf("%+v\n", member1)
	fmt.Printf("%+v\n", member2)
}

func basic2() {
	fmt.Println("\nB2. Predict len and cap")

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
}

func basic3() {
	fmt.Println("\nB3. Missing or zero?")

	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	names := []string{"aigerim", "daniyar", "timur"}

	for _, name := range names {
		score, ok := scores[name]

		if !ok {
			fmt.Println(name, "- no such student")
		} else if score == 0 {
			fmt.Println(name, "- score 0 (present)")
		} else {
			fmt.Println(name, "- score", score)
		}
	}
}

func basic4() {
	fmt.Println("\nB4. Count by year")

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Book Three", Author: "Author Three", Year: 2022},
		{ID: 4, Title: "Book Four", Author: "Author Four", Year: 2020},
		{ID: 5, Title: "Book Five", Author: "Author Five", Year: 2022},
	}

	countByYear := make(map[int]int)

	for _, book := range books {
		countByYear[book.Year]++
	}

	fmt.Println("Books from 2022:", countByYear[2022])
}

func main() {
	basic1()
	basic2()
	basic3()
	basic4()
}
