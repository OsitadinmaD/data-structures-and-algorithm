package main

import (
	"fmt"
	l "listack"
)

func main() {
	s := &l.StackList{}

	l.Push(s, 1)
	l.Push(s, 2)
	l.Push(s, 3)
	l.Push(s, 8)
	l.Push(s, 9)
	l.Push(s, 7)

	//l.Pop(s)
	/* l.Pop(s)
	l.Pop(s)
	l.Pop(s) */

	fmt.Println("Stack size: ", l.Size(s))

	isPresent, position := l.Search(s, 8)

	fmt.Println("Is Stack empty? ", l.IsEmpty(s))
	fmt.Println("Is the value present?", isPresent, ", Node Position: ", position)

	l.PrintStack(s)
}
