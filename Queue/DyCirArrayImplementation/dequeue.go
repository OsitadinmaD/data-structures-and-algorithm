package dycirqueue

import "fmt"

func Dequeue(q *Queue) {
	if q.Rear == -1 {
		fmt.Println("Queue Underflow!")
		return
	}

	if q.Rear+1 == q.Capacity/2 {
		q.Capacity = q.Rear + 1
	}

	temp := make([]int, q.Capacity)

	for i, j := 0, 1; i <= q.Rear; i, j = i+1, j+1 {
		temp[i] = q.Array[j]
	}

	q.Array = temp
	q.Front = 0
	q.Rear--
}
