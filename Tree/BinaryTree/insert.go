package bitree

func Insert(root *BinaryTree, data int) {
	newNode := &BinaryTree{Data: data}

	if root == nil {
		root = newNode
		return
	}

	if newNode.Data < root.Data {
		if root.Left == nil {
			root.Left = newNode
			root.Left.Parent = root
			return
		}
		Insert(root.Left, data)
	} else if newNode.Data > root.Data {
		if root.Right == nil {
			root.Right = newNode
			root.Right.Parent = root
			return
		}
		Insert(root.Right, data)
	}
}
