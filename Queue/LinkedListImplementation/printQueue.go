package liqueue

import "fmt"

func PrintQueue(q *QueueList) {
	if q.Front == nil {
		fmt.Println("Empty Queue!")
		return
	}

	for q.Front != nil {
		fmt.Print(q.Front.Data, " --> ")
		q.Front = q.Front.Next
	}
	fmt.Println(nil)
}
