package bitree

import "fmt"

func InOrder(root *BinaryTree) {
	if root == nil {
		return
	} else {
		InOrder(root.Left)
		fmt.Print(root.Data, " ")
		InOrder(root.Right)
	}
}
