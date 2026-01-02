package cirqueue

import "fmt"

func Enqueue(q *Queue, data int) {
	position := q.Rear + 1
	q.Front = 0

	if position == q.Capacity {
		fmt.Println("Queue Overflow!")
		return
	}

	for i := 0; i <= position; i++ {
		q.Array[position] = data
	}
	q.Rear++

}
