package main

import (
	"fmt"
)

func main() {
	// isEvenOrOdd()

	// multTable_Generator()

	// factorialCalc_For()

	// var num int
	// fmt.Print("Enter number to factor: ")
	// fmt.Scanln(&num)
	// var result = factorialCalc_Rec(num)
	// fmt.Println("Result Factorial:", num, "is", result)

	var name string

	fmt.Print("Enter your name: ")
	fmt.Scan(&name)

	reversed := revereseString(name)
	fmt.Println("Reversed: ", reversed)
}

func isEvenOrOdd() {
	// Even or Odd checker
	var num int

	fmt.Print("Enter a number: ")
	fmt.Scanln(&num)

	if num%2 == 0 {
		fmt.Println(num, "is even")
	} else {
		fmt.Println(num, "is odd")
	}
}

func multTable_Generator() {
	/*
	 * Write a Go program that:
	 *  - Asks the user for a number
	 *  - Prints its multiplication table up to 10.
	 */
	var num int

	fmt.Print("Enter a number that you want to generate a multiplication table: ")
	fmt.Scanln(&num)

	for i := 1; i <= 10; i++ {
		fmt.Println(num, "x", i, "=", num*i)
	}
}

func factorialCalc_For() {
	/*
	   Write a go program that calculates the factorial (For loop)
	*/
	var num int
	var factor = 1

	fmt.Print("Enter a number to factor: ")
	fmt.Scanln(&num)

	if num <= 1 {
		return
	}

	for i := num; i > 1; i-- {
		factor *= i
	}

	fmt.Println("Iterative:", factor)
}

func factorialCalc_Rec(num int) int {
	// /*
	//
	//	Write a g program that calculates the factorial (recursive)
	//
	// */
	if num == 0 || num == 1 {
		return 1
	} else {
		return num * factorialCalc_Rec(num-1)
	}
}

func revereseString(s string) string {
	var reveresed string
	runed := []rune(s)

	for i := (len(runed) - 1); i >= 0; i-- {
		reveresed += string(runed[i])
	}

	return reveresed
}
