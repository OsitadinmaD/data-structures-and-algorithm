package main

import (
	"fmt"
	l "liqueue"
)

func main() {
	q := &l.QueueList{}

	l.Enqueue(q, 1)
	l.Enqueue(q, 2)
	l.Enqueue(q, 3)

	l.Dequeue(q)
	l.Dequeue(q)
	l.Dequeue(q)

	l.Enqueue(q, 2)
	l.Enqueue(q, 3)
	l.Enqueue(q, 1)

	fmt.Println("Front: ", l.Front(q))
	fmt.Println("Rear: ", l.Rear(q))
	//fmt.Println("Size: ", l.Size(q))
	isPresent, position := l.Search(q, 2)
	fmt.Println("Is Value present: ", isPresent, ", Position: ", position)

	l.PrintQueue(q)
}
