package bitree

func Search(root *BinaryTree, data int) bool {
	if root == nil {
		return false
	}

	if root.Data == data {
		return true
	}

	if data < root.Data {
		return Search(root.Left, data)
	} else {
		return Search(root.Right, data)
	}
}
