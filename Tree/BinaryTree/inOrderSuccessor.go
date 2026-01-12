package bitree

// Find the minimum child of the right most node
func FindMinRightMostChild(root *BinaryTree) *BinaryTree {
	if root == nil {
		return nil
	}

	current := root.Right

	if current.Left == nil {
		return current
	}

	var temp *BinaryTree

	for current.Left != nil {
		current = current.Left
		temp = current
	}
	return temp
}
