package main

import (
	c "cirqueue"
	"fmt"
)

const CAPACITY int = 10

func main() {
	array := make([]int, CAPACITY)
	q := &c.Queue{Capacity: CAPACITY, Array: array, Front: 0, Rear: -1}

	c.Enqueue(q, 1)
	c.Enqueue(q, 2)
	c.Enqueue(q, 3)
	c.Enqueue(q, 4)
	c.Enqueue(q, 5)
	c.Enqueue(q, 6)
	c.Enqueue(q, 7)
	c.Enqueue(q, 8)
	c.Enqueue(q, 9)
	c.Enqueue(q, 10)

	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)

	c.Enqueue(q, 1)
	c.Enqueue(q, 2)
	c.Enqueue(q, 3)

	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)
	c.Dequeue(q)

	c.Enqueue(q, 1)
	c.Enqueue(q, 2)
	c.Enqueue(q, 3)

	fmt.Println("Front: ", c.Front(q))
	fmt.Println("Rear: ", c.Rear(q))
	fmt.Println("Size: ", c.Size(q))

	isPresent, position := c.Search(q, 4)
	fmt.Println("Is Present:", isPresent, ", Position: ", position)

	c.PrintQueue(q)
}
