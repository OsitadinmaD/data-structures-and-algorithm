package main

import (
	s "arstack"
	"fmt"
)

const CAPACITY int = 5

func main() {
	capacity := CAPACITY
	array := make([]int, capacity)
	stack := &s.Stack{Capacity: capacity, Array: array, Top: -1}

	s.Push(stack, 1)
	s.Push(stack, 2)
	s.Push(stack, 3)
	s.Push(stack, 4)
	s.Push(stack, 5)

	s.Pop(stack)

	s.Push(stack, 6)
	//s.Push(stack, 7)
	s.Pop(stack)
	s.Pop(stack)
	s.Pop(stack)
	s.Pop(stack)
	s.Pop(stack)
	//s.Pop(stack)

	s.Push(stack, 1)
	s.Push(stack, 2)
	s.Push(stack, 7)
	s.Push(stack, 4)
	s.Push(stack, 5)

	s.Pop(stack)
	s.Pop(stack)

	s.Push(stack, 4)
	s.Push(stack, 5)

	top := s.Top(stack)
	fmt.Println("Top value: ", top)

	size := s.Size(stack)
	fmt.Println("Size of stack: ", size)

	fmt.Println("Is stack empty: ", s.IsEmpty(stack))

	fmt.Println("Is stack full: ", s.IsStackFull(stack))

	valuePresent, index := s.Search(stack, 7)
	fmt.Println("Is value in stack: ", valuePresent, ", Index: ", index)

	s.PrintStack(stack)
}
