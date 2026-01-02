package cirqueue

func Rear(q *Queue) int {
	return q.Array[q.Rear]
}
