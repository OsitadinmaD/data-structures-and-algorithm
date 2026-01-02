package dycirqueue

import "fmt"

func PrintQueue(q *Queue) {
	if q.Rear == -1 {
		fmt.Println("Queue is Empty!")
		return
	}

	fmt.Println(q.Array)
}
