package listack

import "fmt"

func Pop(s *StackList) {
	if s.Top == nil {
		fmt.Println("Stack underflow!")
		return
	}

	s.Top = s.Top.Next
}
