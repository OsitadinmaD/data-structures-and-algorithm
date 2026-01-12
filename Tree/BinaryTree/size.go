package bitree

var count int

func Size(root *BinaryTree) int {
	if root == nil {
		return count
	} else {
		count = count + 1
		Size(root.Left)
		Size(root.Right)
	}
	return count
}
