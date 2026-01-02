package liqueue

func Size(q *QueueList) int {
	if q.Front == nil {
		return 0
	}

	var count int

	for q.Front != nil {
		count++
		q.Front = q.Front.Next
	}
	return count
}
