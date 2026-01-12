package bitree

import (
	f "fmt"
)

func LevelOrder(root *BinaryTree) {
	if root == nil {
		return
	}

	height := Height(root)

	for i := 0; i < height; i++ {
		f.Println("Level: ", i)
		PrintLevel(root, i)
		f.Println()
	}
}

func PrintLevel(root *BinaryTree, levelNumber int) {
	if root == nil {
		return
	}

	if levelNumber == 0 {
		// The First root of the tree
		f.Print(root.Data, " ")
	} else {
		PrintLevel(root.Left, levelNumber-1)
		PrintLevel(root.Right, levelNumber-1)
	}
}
