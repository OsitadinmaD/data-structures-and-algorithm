package dystack

func IsStackFull(s *Stack) bool {
	return s.Top == s.Capacity-1
}
