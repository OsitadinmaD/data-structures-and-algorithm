package dystack

import "fmt"

func Top(s *Stack) interface{} {
	if s.Top == -1 {
		fmt.Println("Empty Stack!")
		return nil
	}

	return s.Array[s.Top]
}
