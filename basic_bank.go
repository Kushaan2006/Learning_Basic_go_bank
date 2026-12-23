package main

import "fmt"

func main() {
	eren := newAccount("eren", 1)
	println(eren.getId())

	grisha := newAccount("grisha", 2)
	karla := newAccount("karla", 3)

	family1 := newFamily("Jager", 1)
	family1.addAccount(eren)
	family1.addAccount(grisha)
	family1.addAccount(karla)
	fmt.Println(family1.getAccounts())

	for _, account := range family1.getAccounts() {
		fmt.Println(*account)
	}

}