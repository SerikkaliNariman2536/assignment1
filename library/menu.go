package library

import (
	"bufio"
	"fmt"
	"strings"
)

func (l *Library) RunMenu(input *bufio.Scanner) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")

		choice, ok := readLine(input, "> ")
		if !ok || choice == "0" {
			return
		}

		switch choice {
		case "1":
			id, ok := readLine(input, "ID: ")
			if !ok {
				return
			}
			title, ok := readLine(input, "Title: ")
			if !ok {
				return
			}
			author, ok := readLine(input, "Author: ")
			if !ok {
				return
			}

			book := Book{ID: id, Title: title, Author: author}
			printResult(l.AddBook(book), "Book added.")

		case "2", "3":
			id, ok := readLine(input, "ID: ")
			if !ok {
				return
			}

			if choice == "2" {
				printResult(l.BorrowBook(id), "Book borrowed.")
			} else {
				printResult(l.ReturnBook(id), "Book returned.")
			}

		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No books available.")
			}
			for _, book := range books {
				fmt.Printf("%s: %s by %s\n", book.ID, book.Title, book.Author)
			}

		default:
			fmt.Println("Invalid option.")
		}
	}
}

func readLine(input *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !input.Scan() {
		return "", false
	}
	return strings.TrimSpace(input.Text()), true
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}
