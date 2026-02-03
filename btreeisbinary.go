package piscine

func BTreeIsBinary(root *TreeNode) bool {
	return isBinary(root, nil, nil)
}

func isBinary(node *TreeNode, min *string, max *string) bool {
	if node == nil {
		return true
	}

	if min != nil && node.Data <= *min {
		return false
	}
	if max != nil && node.Data >= *max {
		return false
	}

	return isBinary(node.Left, min, &node.Data) &&
		isBinary(node.Right, &node.Data, max)
}
