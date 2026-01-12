package main

import (
	b "bitree"
	"fmt"
)

func main() {
	root := b.CreateTree(12)

	b.Insert(root, 5)
	b.Insert(root, 15)
	b.Insert(root, 3)
	b.Insert(root, 7)
	b.Insert(root, 13)
	b.Insert(root, 17)
	b.Insert(root, 1)
	b.Insert(root, 9)
	b.Insert(root, 8)
	b.Insert(root, 11)
	b.Insert(root, 14)
	b.Insert(root, 20)
	b.Insert(root, 18)

	//b.Search(root, 2)
	//b.Delete(root, 12)

	node := b.GetNode(root, 8)
	fmt.Println("Parent1: ", node.Parent)

	//fmt.Println("Parent: ", b.FindParent(root, 13))

	//fmt.Println(b.Search(root, 5))

	fmt.Println(b.FindMaxLeftMostChild(root).Data)
	fmt.Println(b.FindMinRightMostChild(root).Data)

	fmt.Println("Pre-Order Traversal!")
	b.PreOrder(root)
	fmt.Println()

	fmt.Println("Post-Order Traversal!")
	b.PostOrder(root)
	fmt.Println()

	fmt.Println("In-Order Traversal!")
	b.InOrder(root)
	fmt.Println()

	fmt.Println("Level Order Traversal!")
	b.LevelOrder(root)
	fmt.Println()

	fmt.Println("Size: ", b.Size(root))
	fmt.Println("Height: ", b.Height(root))
}
