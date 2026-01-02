package listack

type Node struct {
	Data int
	Next *Node
}

type StackList struct {
	Top  *Node
	Tail *Node
}
