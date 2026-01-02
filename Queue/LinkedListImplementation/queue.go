package liqueue

type Node struct {
	Data int
	Next *Node
}

type QueueList struct {
	Front *Node
	Rear  *Node
}
