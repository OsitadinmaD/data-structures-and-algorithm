package cirqueue

func Size(q *Queue) int {
	return q.Rear + 1
}
