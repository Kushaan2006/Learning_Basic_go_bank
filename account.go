package main

import (
	"errors"
	"fmt"
)

type BankAccount interface {
	getId() int
	getName() string
	getBalance() float64
	getDetails() string
	deposit(amount float64)
	withdraw(amount float64) error
}

type Account struct {
	balance float64
	id      int
	name    string
}

type AccountResponse struct {
    Name    string `json:"name"`
    Id      int    `json:"id"`
    Balance float64 `json:"balance"`
}

func newAccount(name string, id int) *Account {
	return &Account{
		balance: 0.0,
		id:      id,
		name:    name,
	}
}

func (a *Account) getId() int {
	return a.id
}

func (a *Account) getName() string {
	return a.name
}

func (a *Account) getBalance() float64 {
	return a.balance
}

func (a *Account) getDetails() string {
	return fmt.Sprintf("Account Name: %s, Account ID: %d, Balance: %.2f", a.name, a.id, a.balance)
}

func (a *Account) deposit(amount float64) {
	if amount < 1 {
		fmt.Println("Deposit amount must be at least 1.")
		return	
	}
	a.balance += amount
	fmt.Printf("Deposited %.2f to account %s. New balance: %.2f\n", amount, a.name, a.balance)
}

func (a *Account) withdraw(amount float64) error {
	if amount < 1 {
		fmt.Println("Withdrawal amount must be at least 1.")
		return errors.New("Withdrawal amount must be at least 1.")
	}
	if amount > a.balance {
		fmt.Println("Insufficient balance for withdrawal.")
		return errors.New("Insufficient balance for withdrawal.")
	}
	a.balance -= amount
	fmt.Printf("Withdrew %.2f from account %s. New balance: %.2f\n", amount, a.name, a.balance)
	return nil
}