package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

type SliceCatalog struct {
	books []catalog.Book
}

func (s SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, book := range s.books {
		if book.ID == id {
			return book, nil
		}
	}

	return catalog.Book{}, catalog.ErrNotFound
}

var _ catalog.Finder = SliceCatalog{}

// Catalog is faster for 100,000 books because map lookup
// takes O(1) time on average.
// SliceCatalog uses linear search, which takes O(n) time
// in the worst case.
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
func main() {
	c := catalog.New()
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Clean Code", Author: "Robert C. Martin", Year: 2008},
	}
	for _, book := range books {
		if err := c.Add(book); err != nil {
			fmt.Println("error:", err)
			return
		}
	}
	fmt.Println("A1. Rename")
	fmt.Println("Before rename:")
	show(c, 1)
	if err := c.Rename(1, "New Go Book"); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println("After rename:")
	show(c, 1)
	if err := c.Rename(99, "Unknown Book"); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println("\nA2. Search")
	results := c.Search("go")
	for _, book := range results {
		fmt.Println(book)
	}
	fmt.Println("\nA3. Remove")
	fmt.Println("Before remove:")
	for _, book := range c.All() {
		fmt.Println(book)
	}
	if err := c.Remove(2); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println("After remove:")
	for _, book := range c.All() {
		fmt.Println(book)
	}
	fmt.Println("Find third book:")
	show(c, 3)
	fmt.Println("Find removed book:")
	show(c, 2)

	fmt.Println("\nA4. A second implementation")

	sc := SliceCatalog{
		books: c.All(),
	}

	fmt.Println("Using Catalog:")
	show(c, 1)

	fmt.Println("Using SliceCatalog:")
	show(sc, 1)
	show(sc, 42)
}
