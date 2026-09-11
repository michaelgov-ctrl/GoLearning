// https://leetcode.com/problems/evaluate-boolean-binary-tree/
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func evaluateTree(root *TreeNode) bool {
    switch root.Val {
    case 0:
        return false
    case 2:
        return evaluateTree(root.Left) || evaluateTree(root.Right)
    case 3:
        return evaluateTree(root.Left) && evaluateTree(root.Right)
    default:
        return true
    }
}



// https://leetcode.com/problems/binary-tree-preorder-traversal/description/

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func preorderTraversal(root *TreeNode) []int {
    var res []int
    
    var preorder func(node *TreeNode)
    preorder = func(node *TreeNode) {
        if node == nil {
            return
        }

        res = append(res, node.Val)
        preorder(node.Left)
        preorder(node.Right)
    }

    preorder(root)

    return res
}




// https://leetcode.com/problems/binary-tree-postorder-traversal/description/

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func postorderTraversal(root *TreeNode) []int {
    var res []int

    var postorder func(node *TreeNode)
    postorder = func(node *TreeNode) {
        if node == nil {
            return
        }

        postorder(node.Left)
        postorder(node.Right)

        res = append(res, node.Val)
    }

    postorder(root)

    return res
}



// https://leetcode.com/problems/n-ary-tree-postorder-traversal/description/
/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Children []*Node
 * }
 */

func postorder(root *Node) []int {
    var res []int
    var postOrder func(node *Node)
    postOrder = func(node *Node) {
        if node == nil {
            return
        }
        
        for _, n := range node.Children {
            postOrder(n)
        }

        res = append(res, node.Val)
    }

    postOrder(root)
    
    return res
}


// https://leetcode.com/problems/extract-kth-character-from-the-rope-tree/description/
/**
 * Definition for a rope tree node.
 * type RopeTreeNode struct {
 * 	   len   int
 * 	   val   string
 * 	   left  *RopeTreeNode
 * 	   right *RopeTreeNode
 * }
 */

func getKthCharacter(root *RopeTreeNode, k int) byte {
    var sb strings.Builder
    var preorder func(node *RopeTreeNode)
    preorder = func(node *RopeTreeNode) {
        if node == nil {
            return
        }

        sb.WriteString(node.val)
        if sb.Len() >= k {
            return
        }

        preorder(node.left)
        preorder(node.right)
    }

    preorder(root)

    return sb.String()[k-1]
}

// https://leetcode.com/problems/find-all-the-lonely-nodes/description/
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func getLonelyNodes(root *TreeNode) []int {
    var res []int
    var preorder func(node *TreeNode)
    preorder = func(node *TreeNode) {
        if node == nil {
            return
        }

        if node.Left != nil && node.Right == nil {
            res = append(res, node.Left.Val)
        }

        if node.Left == nil && node.Right != nil {
            res = append(res, node.Right.Val)
        }

        preorder(node.Left)
        preorder(node.Right)
    }

    preorder(root)

    return res
}

// https://leetcode.com/problems/maximum-depth-of-n-ary-tree/description/
/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Children []*Node
 * }
 */

func maxDepth(root *Node) int {
    var traverse func(n *Node) int
    traverse = func(n *Node) int {
        if n == nil {
            return 0
        }

        depth := 1
        for _, c := range n.Children {
            depth = max(depth, traverse(c)+1)
        }

        return depth
    }

    return traverse(root)
}

// https://leetcode.com/problems/count-nodes-equal-to-average-of-subtree/description
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func averageOfSubtree(root *TreeNode) int {
    var res int
    var postOrder func(node *TreeNode) (int, int)
    postOrder = func(node *TreeNode) (totalSum, totalCount int) {
        if node == nil {
            return
        }

        leftSum, leftCount := postOrder(node.Left)
        rightSum, rightCount := postOrder(node.Right)
        totalSum = leftSum + rightSum + node.Val
        totalCount = leftCount + rightCount + 1
        if totalSum/totalCount == node.Val {
            res++
        }

        return
    }

    _, _ = postOrder(root)
    
    return res
}

// https://leetcode.com/problems/path-sum/description/
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func hasPathSum(root *TreeNode, targetSum int) bool { 
    var traverse func(node *TreeNode, target int) bool
    traverse = func(node *TreeNode, target int) bool {
        if node == nil {
            return false
        }

        if node.Left == nil && node.Right == nil && target - node.Val == 0 {
            return true
        }

        return traverse(node.Left, target-node.Val) || traverse(node.Right, target-node.Val)
    }

    return traverse(root, targetSum)
}

