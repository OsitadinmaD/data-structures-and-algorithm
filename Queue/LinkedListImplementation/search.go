package liqueue

func Search(q *QueueList, data int) (bool, int) {
	if q.Front == nil {
		return false, -1
	}

	var count int

	for q.Front != nil {
		count++
		if q.Front.Data == data {
			return true, count
		}
		q.Front = q.Front.Next
	}
	return false, -1
}
