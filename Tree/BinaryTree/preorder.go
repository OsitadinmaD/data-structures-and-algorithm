package bitree

import "fmt"

func PreOrder(root *BinaryTree) {
	if root == nil {
		return
	} else {
		fmt.Print(root.Data, " ")
		PreOrder(root.Left)
		PreOrder(root.Right)
	}
}
