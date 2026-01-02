package arstack

func Search(s *Stack, data int) (bool, int) {
	if s.Top == -1 {
		return false, -1
	}

	for i := 0; i <= s.Top; i++ {
		if s.Array[i] == data {
			return true, i
		}
	}
	return false, -1
}
