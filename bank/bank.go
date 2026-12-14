package bank

import (
	"fmt"
	"math"
)

type Transaction struct {
	Kind         string
	Amount       float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if !(amount > 0) || math.IsInf(amount, 0) {
		return fmt.Errorf("amount must be a finite number greater than zero")
	}

	newBalance := a.Balance + amount
	if math.IsInf(newBalance, 0) {
		return fmt.Errorf("resulting balance is too large")
	}

	a.Balance = newBalance
	a.transactions = append(a.transactions, Transaction{
		Kind:         "Deposit",
		Amount:       amount,
		BalanceAfter: a.Balance,
	})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !(amount > 0) || math.IsInf(amount, 0) {
		return fmt.Errorf("amount must be a finite number greater than zero")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}

	a.Balance -= amount
	a.transactions = append(a.transactions, Transaction{
		Kind:         "Withdrawal",
		Amount:       amount,
		BalanceAfter: a.Balance,
	})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
