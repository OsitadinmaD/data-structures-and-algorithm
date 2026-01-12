package bitree

import "fmt"

func PostOrder(root *BinaryTree) {
	if root == nil {
		return
	} else {
		PostOrder(root.Left)
		PostOrder(root.Right)
		fmt.Print(root.Data, " ")
	}
}
