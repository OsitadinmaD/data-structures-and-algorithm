package bitree

func GetNode(root *BinaryTree, data int) *BinaryTree {
	if root == nil {
		return nil
	}

	if root.Data == data {
		return root
	}

	if data < root.Data {
		return GetNode(root.Left, data)
	} else {
		return GetNode(root.Right, data)
	}
}
