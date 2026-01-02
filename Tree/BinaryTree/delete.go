package bitree

func Delete(root *BinaryTree, data int) {
	if root == nil {
		return
	} else {
		if root.Data == data {
			root.Data = 8
			return
		}
		Delete(root.Left, data)
		Delete(root.Right, data)
	}
}
