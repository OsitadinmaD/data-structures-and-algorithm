package listack

func Push(s *StackList, data int) {
	newNode := &Node{Data: data}

	if s.Top == nil {
		s.Top, s.Tail = newNode, newNode
		return
	}

	newNode.Next = s.Top
	s.Top = newNode
}
