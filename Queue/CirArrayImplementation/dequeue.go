package cirqueue

import "fmt"

func Dequeue(q *Queue) {
	if q.Rear == -1 {
		fmt.Println("Queue Underflow!")
		return
	}

	var temp [10]int

	for i := 0; i < len(q.Array); i++ {
		if i+1 < len(q.Array) {
			temp[i] = q.Array[i+1]
		}
	}

	q.Array = temp[:]

	q.Front = 0
	q.Rear--
}
