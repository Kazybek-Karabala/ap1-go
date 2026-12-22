package catalog

import (
	"fmt"
	"strings"
)

func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("rename %d: %w", id, ErrNotFound)
	}
	c.books[i].Title = title
	return nil
}
func (c *Catalog) Search(q string) []Book {
	result := []Book{}
	q = strings.ToLower(q)
	for _, book := range c.books {
		if strings.Contains(strings.ToLower(book.Title), q) {
			result = append(result, book)
		}
	}
	return result
}
func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}
	c.books = append(c.books[:i], c.books[i+1:]...)
	delete(c.byID, id)
	for j := i; j < len(c.books); j++ {
		c.byID[c.books[j].ID] = j
	}
	return nil
}
