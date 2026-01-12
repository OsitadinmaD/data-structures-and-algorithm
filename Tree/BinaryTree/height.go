package bitree

func Height(root *BinaryTree) int {
	if root == nil {
		return 0
	} else {
		treeLeftNodeHeight := Height(root.Left)
		treeRightNodeHeight := Height(root.Right)

		if treeLeftNodeHeight <= treeRightNodeHeight {
			return treeRightNodeHeight + 1
		} else {
			return treeLeftNodeHeight + 1
		}
	}
}
