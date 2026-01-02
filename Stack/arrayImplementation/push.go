package arstack

import "fmt"

func Push(s *Stack, data int) {
	if s.Top == s.Capacity-1 {
		fmt.Println("Stack Overflow!")
		return
	}

	s.Top = s.Top + 1

	for i := 0; i < s.Capacity; i++ {
		if i == s.Top {
			s.Array[i] = data
			return
		}
	}
}
