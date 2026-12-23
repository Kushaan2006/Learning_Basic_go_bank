package main

type Account struct {
	balance float64
	id      int
	name    string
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
