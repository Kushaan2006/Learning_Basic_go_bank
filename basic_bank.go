package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func work() {
	var eren BankAccount = newAccount("eren", 1)
	println(eren.getId())

	grisha := newAccount("grisha", 2)
	karla := newAccount("karla", 3)

	family1 := newFamily("Jager", 1)
	family1.addAccount(eren.(*Account))
	family1.addAccount(grisha)
	family1.addAccount(karla)
	fmt.Println(family1.getAccounts())

	for _, account := range family1.getAccounts() {
		fmt.Println(*account)
	}

	eren.deposit(100)
	eren.withdraw(50)
	eren.withdraw(100)
	eren.deposit(0.5)
	eren.deposit(200)
	eren.withdraw(300)

	fmt.Println(eren.getDetails())

}

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method)
	fmt.Println(r.URL.Path)
	fmt.Println(r.Host)
	fmt.Println(r.RemoteAddr)
	fmt.Fprintln(w, "Welcome to the Bank!")
	// w.Write([]byte("Welcome to the Bank!"))
}

var eren *Account = newAccount("eren", 1)

func getAcc(w http.ResponseWriter, r *http.Request) {
	
	eren.deposit(100)
	eren.withdraw(50)
	eren.withdraw(100)
	eren.deposit(0.5)
	eren.deposit(200)
	eren.withdraw(300)

	response := AccountResponse{
		Name:    eren.getName(),
		Id:      eren.getId(),
		Balance: eren.getBalance(),
	}
	
	data, err := json.Marshal(response)
	// data, err := json.Marshal(eren)
	if err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}
	// w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func createAcc(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusInternalServerError)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"msg": "fail",
		})
		return
	}
	fmt.Println("Received data:", string(data))
	w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusOK)

json.NewEncoder(w).Encode(map[string]string{
    "msg": "success",
})
}

func main() {
	work()
	http.HandleFunc("GET /", home)
	http.HandleFunc("GET /getAcc", getAcc)
	http.HandleFunc("POST /createAcc", createAcc);
	err :=http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
