package dystack

import "fmt"

func PrintStack(s *Stack) {
	if s.Top == -1 {
		fmt.Println("Empty Stack!")
		return
	}

	array := s.Array
	length := s.Capacity

	fmt.Print("[")

	for i := 0; i < length; i++ {
		if i != length-1 {
			fmt.Print(array[i], ", ")
		} else {
			fmt.Print(array[i])
		}
	}

	fmt.Println("]")
}
