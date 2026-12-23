/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
	return isValid(root, math.MinInt64, math.MaxInt64)
}

func isValid(node *TreeNode, left int64, right int64) bool {
	if node == nil {
		return true
	}
	value := int64(node.Val)

	if value <= left || value >= right {
		return false
	}

	return isValid(node.Left, left, value) && isValid(node.Right, value, right)
	
}
