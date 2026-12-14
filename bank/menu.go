package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func (a *BankAccount) RunMenu(input *bufio.Scanner) {
	for {
		fmt.Printf("\n=== Bank: %s (%s) ===\n", a.HolderName, a.AccountNumber)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")

		if !input.Scan() {
			return
		}

		choice := strings.TrimSpace(input.Text())
		switch choice {
		case "1", "2":
			fmt.Print("Amount: ")
			if !input.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(strings.TrimSpace(input.Text()), 64)
			if err != nil {
				fmt.Println("Error: enter a valid number.")
				continue
			}

			if choice == "1" {
				err = a.Deposit(amount)
			} else {
				err = a.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Printf("Success. Balance: %.2f\n", a.GetBalance())

		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())

		case "4":
			if len(a.transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for _, transaction := range a.transactions {
				fmt.Printf("%s: %.2f, balance: %.2f\n",
					transaction.Kind, transaction.Amount, transaction.BalanceAfter)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}
