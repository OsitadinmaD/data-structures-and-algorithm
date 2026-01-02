package dystack

func Push(s *Stack, data int) {
	if s.Top == s.Capacity-1 {
		newArray := make([]int, s.Capacity*2)
		s.Capacity = s.Capacity * 2

		for i := 0; i <= s.Top; i++ {
			newArray[i] = s.Array[i]
		}

		s.Array = newArray
	}

	s.Top = s.Top + 1

	for i := 0; i < s.Capacity; i++ {
		if i == s.Top {
			s.Array[i] = data
			return
		}
	}
}
