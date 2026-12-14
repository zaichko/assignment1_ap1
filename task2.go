package main

import (
	"fmt"
	"strings"
)

const MinYear, MaxYear = 1450, 2026

type Publisher struct {
	Name, City string
}

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Pages     int
	Publisher Publisher
	Available bool
}

func NewBook(id int, title, author string, year, pages int, pub Publisher) (Book, error) {
	title = strings.TrimSpace(title)
	author = strings.TrimSpace(author)

	if id <= 0 {
		return Book{}, fmt.Errorf("id must be positive, got %d", id)
	}

	if title == "" {
		return Book{}, fmt.Errorf("title must not be empty")
	}

	if author == "" {
		return Book{}, fmt.Errorf("author must not be empty")
	}

	if year < MinYear || year > MaxYear {
		return Book{}, fmt.Errorf("year %d out of range %d-%d", year, MinYear, MaxYear)
	}

	if pages <= 0 {
		return Book{}, fmt.Errorf("pages must be positive, got %d", pages)
	}

	return Book{
		ID:        id,
		Title:     title,
		Author:    author,
		Year:      year,
		Pages:     pages,
		Publisher: pub,
		Available: true,
	}, nil
}

func Borrow(b *Book) error {
	if !b.Available {
		return fmt.Errorf("book %d (%q) is already borrowed", b.ID, b.Title)
	}

	b.Available = false
	return nil
}

func Return(b *Book) error {
	if b.Available {
		return fmt.Errorf("book %d (%q) is not borrowed", b.ID, b.Title)
	}

	b.Available = true
	return nil
}

func Describe(b Book) string {
	status := "available"

	if !b.Available {
		status = "borrowed"
	}

	return fmt.Sprintf(
		"#%d %s by %s (%d, %s, %s), %d pages, %s",
		b.ID,
		b.Title,
		b.Author,
		b.Year,
		b.Publisher.Name,
		b.Publisher.City,
		b.Pages,
		status,
	)
}

func main() {
	book, err := NewBook(
		1,
		"The Gopher's Handbook",
		"A. Gopher",
		2026,
		352,
		Publisher{
			Name: "Steppe Press",
			City: "Astana",
		},
	)

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(Describe(book))

	_, err = NewBook(2, "   ", "A. Gopher", 2026, 352, Publisher{})
	fmt.Println("error:", err)

	_, err = NewBook(3, "Invalid Book", "A. Gopher", 1200, 352, Publisher{})
	fmt.Println("error:", err)

	_, err = NewBook(0, "Invalid Book", "A. Gopher", 2026, 352, Publisher{})
	fmt.Println("error:", err)

	err = Borrow(&book)
	fmt.Printf("borrow: %v\n", err)

	err = Borrow(&book)
	fmt.Printf("borrow: %v\n", err)

	fmt.Println(Describe(book))

	err = Return(&book)
	fmt.Printf("return: %v\n", err)

	err = Return(&book)
	fmt.Printf("return: %v\n", err)

	copy := book

	copy.Title = "A Changed Copy"
	copy.Publisher.City = "Almaty"

	fmt.Printf("original: %s / %s\n", book.Title, book.Publisher.City)
	fmt.Printf("copy:     %s / %s\n", copy.Title, copy.Publisher.City)

	fmt.Println("equal after copy?", book == copy)
}
