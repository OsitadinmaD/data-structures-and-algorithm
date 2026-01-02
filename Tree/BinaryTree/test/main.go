package main

import (
	b "bitree"
	"fmt"
)

func main() {
	root := &b.BinaryTree{Data: 10}

	b.Insert(root, 5)
	b.Insert(root, 9)
	b.Insert(root, 6)
	b.Insert(root, 7)
	b.Insert(root, 3)
	b.Insert(root, 4)

	b.Delete(root, 6)

	b.PreOrder(root)
	fmt.Println()
}
