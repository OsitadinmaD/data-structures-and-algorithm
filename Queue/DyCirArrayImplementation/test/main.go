package main

import (
	d "dycirqueue"
	"fmt"
)

const CAPACITY int = 5

func main() {
	array := make([]int, CAPACITY)

	q := &d.Queue{Rear: -1, Front: 0, Capacity: CAPACITY, Array: array}

	d.Enqueue(q, 1)
	d.Enqueue(q, 2)
	d.Enqueue(q, 3)
	d.Enqueue(q, 4)
	d.Enqueue(q, 5)
	d.Enqueue(q, 6)
	d.Enqueue(q, 7)
	d.Enqueue(q, 8)
	d.Enqueue(q, 9)
	d.Enqueue(q, 10)
	d.Enqueue(q, 11)

	d.Dequeue(q)
	d.Dequeue(q)

	d.Enqueue(q, 1)
	d.Enqueue(q, 2)

	d.Dequeue(q)
	d.Dequeue(q)
	d.Dequeue(q)
	d.Dequeue(q)
	d.Dequeue(q)
	d.Dequeue(q)
	d.Dequeue(q)

	fmt.Println("Front:", d.Front(q))
	fmt.Println("Rear:", d.Rear(q))
	fmt.Println("Size:", d.Size(q))

	isPresent, position := d.Search(q, 2)
	fmt.Println("Is value present?", isPresent, "Position:", position)

	d.PrintQueue(q)
}
