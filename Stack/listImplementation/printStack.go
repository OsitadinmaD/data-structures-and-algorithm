package listack

import "fmt"

func PrintStack(s *StackList) {
	if s.Top == nil {
		return
	}

	for s.Top != nil {
		fmt.Print(s.Top.Data, " --> ")
		s.Top = s.Top.Next
	}
	fmt.Println(nil)
}
