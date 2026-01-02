package liqueue

func IsEmpty(q *QueueList) bool {
	return q.Front == nil
}
