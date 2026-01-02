package dycirqueue

type Queue struct {
	Rear, Front int
	Capacity    int
	Array       []int
}
