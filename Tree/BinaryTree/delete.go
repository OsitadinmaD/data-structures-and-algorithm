package bitree

/*
3 cases to consider
1. one child node
2. only the root node
3. two child node
*/

func Delete(root *BinaryTree, data int) *BinaryTree {
	if root == nil {
		return root
	}

	if data < root.Data {
		root.Left = Delete(root.Left, data)
	} else if data > root.Data {
		root.Right = Delete(root.Right, data)
	} else { // Where the roots data equals the data given

		// Considering the case of no child or one child
		if root.Left == nil {
			return root.Right // if the right node is nil it will also return nil
		} else if root.Right == nil {
			return root.Left // if the left node is nil it will also return nil
		}

		// Cosidering the case of two children
		// Using the In-Order Predecessor
		if root.Left != nil && root.Right != nil {
			temp := FindMaxLeftMostChild(root) // InOrder Predecessor
			root.Data = temp.Data

			// Recursively delete the maximum child of the leftmost node to avoid duplicates
			root.Left = Delete(root.Left, root.Data)
		}
	}
	return root
}
