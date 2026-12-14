package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/SerikkaliNariman2536/assignment1/bank"
	"github.com/SerikkaliNariman2536/assignment1/company"
	"github.com/SerikkaliNariman2536/assignment1/library"
	"github.com/SerikkaliNariman2536/assignment1/shapes"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	catalog := library.NewLibrary()
	account := &bank.BankAccount{
		AccountNumber: "A001",
		HolderName:    "Nariman",
	}
	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !input.Scan() {
			if err := input.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Input error:", err)
			}
			return
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			catalog.RunMenu(input)
		case "2":
			shapes.PrintDemo()
		case "3":
			if err := company.PrintDemo(); err != nil {
				fmt.Println("Error:", err)
			}
		case "4":
			account.RunMenu(input)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
