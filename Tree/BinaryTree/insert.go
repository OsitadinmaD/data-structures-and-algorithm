package bitree

func Insert(root *BinaryTree, data int) *BinaryTree {
	newNode := &BinaryTree{Data: data}

	if root == nil {
		root = newNode
		return root
	}

	if newNode.Data < root.Data {
		root.Left = Insert(root.Left, data)
	} else if newNode.Data > root.Data {
		root.Right = Insert(root.Right, data)
	}
	return root
}
