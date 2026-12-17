package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(accNumber string, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accNumber,
		HolderName:    holderName,
		Balance:       0,
		Transactions:  []string{},
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("error: amount must be greater than zero, your amount is %.2f", amount)
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("([%s]Deposit: %.2f, balance: %.2f)", a.HolderName, amount, a.Balance))
	fmt.Println("Deposit successful, balance:", a.Balance)
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("error: amount must be greater than zero, your amount is %.2f", amount)
	}
	if amount > a.Balance {
		return fmt.Errorf("error: not enough balance, balance: %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("([%s]Withdraw: %.2f, balance: %.2f)", a.HolderName, amount, a.Balance))
	fmt.Println("Withdraw successful, balance:", a.Balance)
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) GetTransactions() []string {
	return a.Transactions
}

func (a *BankAccount) Run(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Bank ---")
		fmt.Println("1) Deposit  2) Withdraw  3) Balance  4) Transaction history  0) Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Println("Enter deposit amount")
			fmt.Print("> ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err = a.Deposit(amount); err != nil {
				fmt.Println(err.Error())
			}
		case "2":
			fmt.Println("Enter withdraw amount")
			fmt.Print("> ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err = a.Withdraw(amount); err != nil {
				fmt.Println(err.Error())
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			txs := a.GetTransactions()
			if len(txs) == 0 {
				fmt.Println("No transactions yet")
			}
			for i, tx := range txs {
				fmt.Printf("%d. %s\n", i+1, tx)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
