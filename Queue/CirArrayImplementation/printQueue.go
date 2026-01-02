package cirqueue

import "fmt"

func PrintQueue(q *Queue) {
	if q.Rear == -1 {
		fmt.Println("Empty Queue")
		return
	}

	fmt.Println(q.Array)
}
