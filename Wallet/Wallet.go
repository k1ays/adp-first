package Wallet

import "fmt"

type Wallet struct {
	Balance float64
}

func (w *Wallet) Add(amount float64) {
	w.Balance += amount
}
func (w *Wallet) Spend(amount float64) bool {
	if amount > w.Balance {
		return false
	}
	w.Balance -= amount
	return true
}
func (w *Wallet) GetBalance() float64 {
	return w.Balance
}

func Run() {
	w := Wallet{Balance: 100}

	var c int
	for {
		fmt.Printf("Balance: $%.0f\n", w.GetBalance())
		fmt.Println("1. Add\n2. Spend\n3. Back")
		fmt.Scan(&c)

		switch c {
		case 1:
			var a float64
			fmt.Print("Amount: ")
			fmt.Scan(&a)
			w.Add(a)
		case 2:
			var a float64
			fmt.Print("Amount: ")
			fmt.Scan(&a)
			if !w.Spend(a) {
				fmt.Println("Not enough")
			}
		case 3:
			return
		}
	}
}
