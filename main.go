package main

import (
	"adp/Employee"
	"adp/Gym"
	"adp/Wallet"
	"adp/hotel"
	"fmt"
	"os"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	for {
		fmt.Println("1) Hotel room reserv system")
		fmt.Println("2) Employee salary system")
		fmt.Println("3) Gym system")
		fmt.Println("4) Wallet transaction system")
		fmt.Println("5) Exit")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			Hotel.Run()
		case 2:
			Employee.Run()
		case 3:
			Gym.Run()
		case 4:
			Wallet.Run()
		case 5:
			fmt.Println("exittin from system")
			os.Exit(0)
		default:
			fmt.Println("Invalid choice")
		}
	}
}
