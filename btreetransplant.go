package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node == nil {
		return root
	}

	// Update rplc's parent if rplc is not nil
	if rplc != nil {
		rplc.Parent = node.Parent
	}

	if node.Parent == nil {
		// node is root
		return rplc
	} else if node.Parent.Left == node {
		node.Parent.Left = rplc
	} else if node.Parent.Right == node {
		node.Parent.Right = rplc
	}

	return root
}
