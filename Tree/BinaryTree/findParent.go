package bitree

var parent *BinaryTree

// Find the parent using the data it holds
func FindParent(root *BinaryTree, data int) *BinaryTree {
	if root == nil {
		return nil
	}

	current := root

	if current.Data == data {
		return parent
	}

	parent = current

	if data < current.Data {
		return FindParent(current.Left, data)
	} else {
		return FindParent(current.Right, data)
	}
}
