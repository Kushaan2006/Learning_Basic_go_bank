package main

type family struct {
	id       int
	name     string
	accounts []*Account
}

func newFamily(name string, id int) *family {
	return &family{
		id:       id,
		name:     name,
		accounts: []*Account{},
	}
}

func (f *family) addAccount(account *Account) {
	f.accounts = append(f.accounts, account)
}

func (f *family) getAccounts() []*Account {
	return f.accounts
}