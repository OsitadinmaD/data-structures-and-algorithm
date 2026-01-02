package arstack

import "fmt"

func Top(s *Stack) interface{} {
	if s.Top == -1 {
		fmt.Println("Empty Stack!")
		return nil
	}

	for i := 0; i <= s.Top; i++ {
		if i == s.Top {
			return s.Array[i]
		}
	}
	return nil
}
