package dystack

func Size(s *Stack) int {
	if s.Top == -1 {
		return 0
	}

	return s.Top + 1
}
