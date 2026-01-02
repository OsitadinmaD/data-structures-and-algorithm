package dycirqueue

func Enqueue(q *Queue, data int) {
	q.Front = 0
	position := q.Rear + 1

	if position == q.Capacity {
		q.Capacity = q.Capacity * 2
		temp := make([]int, q.Capacity)
		copy(temp, q.Array)
		q.Array = temp
	}

	for i := 0; i <= position; i++ {
		q.Array[position] = data
	}
	q.Rear++
}
