package liqueue

func Enqueue(q *QueueList, data int) {
	newNode := &Node{Data: data}

	if q.Front == nil {
		q.Front, q.Rear = newNode, newNode
		return
	}

	q.Rear.Next = newNode
	q.Rear = newNode
}
