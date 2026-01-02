package liqueue

import "fmt"

func Dequeue(q *QueueList) {
	if q.Front == nil {
		fmt.Println("The Queue is empty!")
		return
	}

	q.Front = q.Front.Next
}
