package listack

func Search(s *StackList, data int) (bool, int) {
	if s.Top == nil {
		return false, 0
	}

	var count int
	var isPresent bool

	for s.Top != nil {
		if s.Top.Data == data {
			isPresent = true
			break
		}
		count = count + 1
		s.Top = s.Top.Next
	}
	return isPresent, count
}
