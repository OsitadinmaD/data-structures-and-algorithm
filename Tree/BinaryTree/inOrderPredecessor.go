package bitree

// Find the maximum child of the leftmost node
func FindMaxLeftMostChild(root *BinaryTree) *BinaryTree {
	if root == nil {
		return nil
	}

	current := root.Left

	if current.Right == nil {
		return current
	}

	var temp *BinaryTree

	for current.Right != nil {
		current = current.Right
		temp = current
	}
	return temp
}
