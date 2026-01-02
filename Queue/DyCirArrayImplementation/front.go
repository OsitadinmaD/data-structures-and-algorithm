package dycirqueue

func Front(q *Queue) int {
	return q.Array[q.Front]
}
