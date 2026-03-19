package main

import f "fmt"

/*
Scenario:

		You’re at the store with a fixed budget.
		You want a program that helps you decide
		if you can afford all the items you plan to buy.

		* Requirements:
		  - Ask the user for their budget.
		  - Ask how many items they want to buy.

		* For each item:
		  - Ask for the item’s name.
		  - Ask for its price.
		  - Keep a running total.

		* At the end:
	 	  - Print the total cost.
	 	  - Print whether the user stayed within budget, exactly matched, or went over.
		  - If over budget, show by how much.

	-> Example:

			Enter your budget: 500
			How many items? 3

			Enter item name: Milk
			Enter item price: 120

			Enter item name: Bread
			Enter item price: 80

			Enter item name: Eggs
			Enter item price: 150

			Total cost: 350
			You are within budget! Remaining: 150
*/
func groceryBudget() {
	f.Println("Hi, Welcome to grocery budget helper program.")
	f.Println("You can use this to help you calculate the total items you are going to buy and subtract them with your budget.")

	var budget float32
	var itemCount int
	var total float32

	// Define the size of the item names and prices
	item_names := make([]string, itemCount)
	item_prices := make([]float32, itemCount)

	f.Print("How much is your budget?: ")
	f.Scan(&budget)

	f.Print("How many items?: ")
	f.Scan(&itemCount)

	for i := 0; i <= itemCount; i++ {
		f.Print("Enter item name: ")
		f.Scan(item_names[i])

		f.Print("Enter item price: ")
		f.Scan(item_prices[i])

		total += item_prices[i]
	}

	f.Println("Toatl cost: ", total)

	if total <= budget {
		f.Println("You are within budget! Remaining: ", total-budget)
	} else {
		f.Println("You went over budget by ", budget-total)
	}
}
