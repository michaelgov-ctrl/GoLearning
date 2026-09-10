// https://leetcode.com/problems/insert-greatest-common-divisors-in-linked-list/description/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func insertGreatestCommonDivisors(head *ListNode) *ListNode {
    curr := head
    for curr != nil && curr.Next != nil {
        next := curr.Next
        curr.Next = &ListNode{
            Val:  gcd(curr.Val, next.Val),
            Next: next,
        }
        curr = next
    }
    return head
}

func gcd(a, b int) int {
    if b==0 {
        return a
    }
    return gcd(b,a%b)
}

// https://leetcode.com/problems/reverse-linked-list/description/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func reverseList(head *ListNode) *ListNode {
    var res *ListNode
    for head != nil {
        res = &ListNode{
            Val: head.Val,
            Next: res,
        }
        head = head.Next
    }

    return res
}


// https://leetcode.com/problems/add-two-numbers/description/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    head := &ListNode{}
    current, carry := head, 0

    for l1 != nil || l2 != nil || carry > 0 {
        sum := carry

        if l1 != nil {
            sum += l1.Val
            l1 = l1.Next
        }

        if l2 != nil {
            sum += l2.Val
            l2 = l2.Next
        }

        carry = sum / 10
        current.Next = &ListNode{Val: sum % 10}
        current = current.Next
    }

    return head.Next
}



// https://leetcode.com/problems/intersection-of-two-linked-lists/description/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func getIntersectionNode(headA, headB *ListNode) *ListNode {
    visited := make(map[*ListNode]bool)
	for a, b := headA, headB; a != nil || b != nil; {
		if a != nil {
			if visited[a] {
				return a
			}
			visited[a] = true
			a = a.Next
		}

		if b != nil {
			if visited[b] {
				return b
			}
			visited[b] = true
			b = b.Next
		}
	}
    return nil
}


// https://leetcode.com/problems/merge-nodes-in-between-zeros/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func mergeNodes(head *ListNode) *ListNode {
    res, curr, sum := &ListNode{}, head.Next, 0
    tail := res
    for curr != nil {
        if curr.Val == 0 {
            tail.Next = &ListNode{Val: sum}
            tail = tail.Next
            sum = 0
        } else {
            sum += curr.Val
        }

        curr = curr.Next
    }

    return res.Next
}


// NOTE:
// [] -> []
/*
head = &ListNode{
	Val: x,
 	Next: head,
}
*/

// [] <- []
/*
tail.Next = &ListNode{Val: x}
tail = tail.Next
*/


// https://leetcode.com/problems/search-in-a-binary-search-tree/description/
// this could be improved with searching whether the current value is greater or less than 'val' since left is less and right is greater.
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func searchBST(root *TreeNode, val int) *TreeNode {
    return dfs(root, val)
}

func dfs(root *TreeNode, val int) *TreeNode {
    if root == nil {
        return nil
    }

    if root.Val == val {
        return root
    }

    left := dfs(root.Left, val)
    if left != nil {
        return left
    }

    right := dfs(root.Right, val)
    if right != nil {
        return right
    }

    return nil
}



// https://leetcode.com/problems/average-of-levels-in-binary-tree/description/
// this could be optimized to carry just the count & sum for each level
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func averageOfLevels(root *TreeNode) []float64 {
    levels := [][]int{}
    flatten(root, 0, &levels)
    
    res := make([]float64, len(levels))
    for i, l := range levels {
        sum := 0
        for _, n := range l {
            sum += n
        }
        res[i] = float64(sum) / float64(len(l))
    }

    return res
}

func flatten(root *TreeNode, level int, res *[][]int) {
    if root == nil {
        return
    }

    if (len(*res) <= level) {
        *res = append(*res, []int{})
    }

    (*res)[level] = append((*res)[level], root.Val)

    flatten(root.Left, level + 1, res)
    flatten(root.Right, level + 1, res)
} 



// https://leetcode.com/problems/binary-tree-inorder-traversal/description/

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func inorderTraversal(root *TreeNode) []int {
    var res []int
    inOrder(root, &res)
    return res
}

func inOrder(node *TreeNode, res *[]int) {
    if node == nil {
        return
    }

    // in order - leftmost first
    inOrder(node.Left, res)

    *res = append(*res, node.Val)

    // go right on the way back up the call
    inOrder(node.Right, res)
}




// https://leetcode.com/problems/same-tree/description/

// 1. my solution

type optional struct {
    v int
    exists bool
}

func newOptional(v *int, exists bool) optional {
    tv := 0
    if v != nil {
        tv = *v
    }

    return optional{
        v: tv,
        exists: exists,
    }
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSameTree(p *TreeNode, q *TreeNode) bool {
    pch, qch := make(chan optional), make(chan optional)

    go Walk(p, pch)
    go Walk(q, qch)

    for {
        pv, pok := <-pch
        qv, qok := <-qch

        if pok != qok || pv.exists != qv.exists || pv.v != qv.v {
            return false
        }

        fmt.Println(pv, qv)
        if !pok {
            break
        }
    }

    return true
}

func Walk(t *TreeNode, ch chan optional) {
    defer close(ch)

    var walk func(t *TreeNode)
    walk = func(t *TreeNode) {
        if t == nil {
            ch <- newOptional(nil, false)
            return
        }

        ch <- newOptional(&t.Val, true)

        walk(t.Left)
        walk(t.Right)
    }
    walk(t)
}

// 2. simpler solution...

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSameTree(p *TreeNode, q *TreeNode) bool {
    if p == nil && q == nil {
        return true
    }

    if (p == nil || q == nil) || p.Val != q.Val {
        return false
    }

    return isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right)
}



// https://leetcode.com/problems/sum-of-left-leaves/description/
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func sumOfLeftLeaves(root *TreeNode) int {
    var (
        res int
        dfs func(node *TreeNode)
    )

    dfs = func(node *TreeNode) {
        if node == nil {
            return
        }

        if node.Left != nil && node.Left.Left == nil && node.Left.Right == nil {
            res += node.Left.Val
        }

        dfs(node.Left)
        dfs(node.Right)
    }

    dfs(root)
    return res
}


// https://leetcode.com/problems/merge-two-binary-trees/description/
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func mergeTrees(root1 *TreeNode, root2 *TreeNode) *TreeNode {
    if root1 == nil {
        return root2
    }

    if root2 == nil {
        return root1
    }

    newRoot := &TreeNode{
        Val: root1.Val + root2.Val,
    }

    newRoot.Left = mergeTrees(root1.Left, root2.Left)
    newRoot.Right = mergeTrees(root1.Right, root2.Right)

    return newRoot
}


// https://leetcode.com/problems/maximum-depth-of-binary-tree/description/
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func maxDepth(root *TreeNode) int {
    var (
        postOrder func(*TreeNode)
        res, depth int
    )

    postOrder = func(r *TreeNode) {
        if r == nil {
            res = max(res, depth)
            return
        }

        depth++
        postOrder(r.Left)
        postOrder(r.Right)
        depth--
    }

    postOrder(root)

    return res
}

// or

func maxDepth(root *TreeNode) int {
	if root == nil {
        return 0
    }

	right := maxDepth(root.Right)
    left := maxDepth(root.Left)

    return 1 + max(right, left)
}

// https://leetcode.com/problems/convert-doubly-linked-list-to-array-i/description/
/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Prev *Node
 * }
 */
func toArray(head *Node) []int {
    var res []int
    for head != nil {
        res = append(res, head.Val)
        head = head.Next
    }
    return res
}

// https://leetcode.com/problems/print-immutable-linked-list-in-reverse/description/

/*   Below is the interface for ImmutableListNode, which is already defined for you.
 *
 *   type ImmutableListNode struct {
 *       
 *   }
 *
 *   func (this *ImmutableListNode) getNext() ImmutableListNode {
 *		// return the next node.
 *   }
 *
 *   func (this *ImmutableListNode) printValue() {
 *		// print the value of this node.
 *   }
 */

func printLinkedListInReverse(head ImmutableListNode) {
    for head != nil {
        defer head.printValue()
        head = head.getNext()
    }
}

// https://leetcode.com/problems/linked-list-frequency/description/

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func frequenciesOfElements(head *ListNode) *ListNode {
    freq := make(map[int]int)
    var traverse func(node *ListNode)
    traverse = func(node *ListNode) {
        if node == nil {
            return
        }
        freq[node.Val]++
        traverse(node.Next)
    }
    traverse(head)
    return mapToLinkedList(freq)
}

func mapToLinkedList(m map[int]int) *ListNode {
    res := &ListNode{}
    curr := res
    for _, v := range m {
        curr.Next = &ListNode{
            Val: v,
        }
        curr = curr.Next
    }

    return res.Next
}


// https://leetcode.com/problems/merge-two-sorted-lists/description/
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func mergeTwoLists(l1 *ListNode, l2 *ListNode) *ListNode {
    res := &ListNode{}
    curr := res
    for l1 != nil && l2 != nil {
        if l1.Val <= l2.Val {
            curr.Next = l1
            l1 = l1.Next
        } else {
            curr.Next = l2
            l2 = l2.Next
        }
        curr = curr.Next
    }
    if l1 != nil {
        curr.Next = l1
    }
    if l2 != nil {
        curr.Next = l2
    }
    return res.Next
}

// https://leetcode.com/problems/delete-node-in-a-linked-list/description/
// delete self
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func deleteNode(node *ListNode) {
    *node = *node.Next
}
