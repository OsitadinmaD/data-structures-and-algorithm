package listack

func Size(s *StackList) int {
	if s.Top == nil {
		return 0
	}

	var count int

	for s.Top != nil {
		count++
		s.Top = s.Top.Next
	}
	return count
}
