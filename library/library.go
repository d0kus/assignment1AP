package library

import (
	"bufio"
	"fmt"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	_, exists := l.Books[b.ID]
	if !exists {
		l.Books[b.ID] = b
		return nil
	}
	return fmt.Errorf("book with id %s already exists", b.ID)
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if exists {
		if book.IsBorrowed {
			return fmt.Errorf("book with id %s is already borrowed", id)
		}
		book.IsBorrowed = true
		l.Books[id] = book
		return nil
	}
	return fmt.Errorf("book with id %s does not exist", id)
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if exists {
		if !book.IsBorrowed {
			return fmt.Errorf("book with id %s is not borrowed", id)
		}
		book.IsBorrowed = false
		l.Books[id] = book
		return nil
	}
	return fmt.Errorf("book with id %s does not exist", id)
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) Run(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Library ---")
		fmt.Println("1) Add book  2) Borrow book  3) Return book  4) List available books  0) Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter ID> ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Enter Title> ")
			if !scanner.Scan() {
				return
			}
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Enter Author> ")
			if !scanner.Scan() {
				return
			}
			author := strings.TrimSpace(scanner.Text())

			book := Book{
				ID:     id,
				Title:  title,
				Author: author,
			}
			if err := l.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully")
			}
		case "2":
			fmt.Print("Enter ID> ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully")
			}
		case "3":
			fmt.Print("Enter ID> ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := l.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No books found")
			}
			for _, book := range books {
				fmt.Printf("[%s] %s by %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("invalid choice")
		}
	}
}
