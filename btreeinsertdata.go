package piscine

type TreeNode struct {
    Left, Right, Parent *TreeNode
    Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
    // If the tree is empty (very first insertion), create new root
    if root == nil {
        return &TreeNode{Data: data}
    }

    // Start from root and traverse to find insertion point
    current := root
    var parent *TreeNode

    for current != nil {
        parent = current
        if data < current.Data {
            current = current.Left
        } else {
            current = current.Right
        }
    }

    // Create the new node
    newNode := &TreeNode{
        Data:   data,
        Parent: parent,
    }

    // Attach the new node to its parent
    if data < parent.Data {
        parent.Left = newNode
    } else {
        parent.Right = newNode
    }

    // Return the original root (which never changes after first insertion)
    return root
}
