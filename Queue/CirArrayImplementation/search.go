package cirqueue

func Search(q *Queue, data int) (bool, int) {
	if q.Rear == -1 {
		return false, -1
	}

	for i := 0; i <= q.Rear; i++ {
		if q.Array[i] == data {
			return true, i + 1
		}
	}
	return false, -1
}
