package main

import "fmt"

func main() {
	houseValue := 100     // The house contains the number 100
	var addressPaper *int // A piece of paper that can hold a house address

	addressPaper = &houseValue

	// Looking at what is inside the house using the address
	fmt.Println("The value in the house is: ", *addressPaper)

	// Changing the furniture inside the house via the address
	*addressPaper = 200
	// Now houseValue is 200!

	fmt.Println("The value in the house is: ", *addressPaper)
}
