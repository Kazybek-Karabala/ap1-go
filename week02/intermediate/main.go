package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func intermediate1() {
	fmt.Println("I1. Fix the bug")
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))
}

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)
	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}
	return result
}

func intermediate2() {
	fmt.Println("\nI2. Group by author")
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2021},
	}

	grouped := byAuthor(books)
	author := "Alex Edwards"
	fmt.Println("Books by", author)
	for _, book := range grouped[author] {
		fmt.Println(book.Title)
	}
}
func intermediate3() {
	fmt.Println("\nI3. Predict sharing")

	//[1 2 99 4]
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

var _ catalog.Finder = emptyFinder{}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

func intermediate4() {
	fmt.Println("\nI4. Your own Finder")
	show(emptyFinder{}, 42)
}

func main() {
	intermediate1()
	intermediate2()
	intermediate3()
	intermediate4()
}
