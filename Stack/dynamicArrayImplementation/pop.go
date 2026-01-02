package dystack

import "fmt"

func Pop(s *Stack) {
	if s.Top == -1 {
		fmt.Println("Stack underflow!")
		return
	}

	if s.Top == s.Capacity/2 {
		s.Capacity = s.Top
	}

	currentTop := s.Top - 1
	tempArray := make([]int, s.Capacity)
	array := s.Array

	for i := 0; i < s.Top; i++ {
		tempArray[i] = array[i]
	}

	s.Array = tempArray
	s.Top = currentTop
}
