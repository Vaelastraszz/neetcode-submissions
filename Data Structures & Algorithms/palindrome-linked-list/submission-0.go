/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func isPalindrome(head *ListNode) bool {
    slow, fast := head, head

    // 1. Trouver le milieu de la liste
    for fast != nil && fast.Next != nil {
        slow = slow.Next
        fast = fast.Next.Next
    }

    // Ignorer l'élément central si la longueur est impaire
    if fast != nil {
        slow = slow.Next
    }

    // 2. Inverser la seconde moitié
    var prev *ListNode
    curr := slow

    for curr != nil {
        next := curr.Next
        curr.Next = prev
        prev = curr
        curr = next
    }

    // 3. Comparer les deux moitiés
    pos1, pos2 := head, prev

    for pos2 != nil {
        if pos1.Val != pos2.Val {
            return false
        }

        pos1 = pos1.Next
        pos2 = pos2.Next
    }

    return true
}

// 1, 2, 3, 4, 5, 4, 3, 2, 1

//1, 2, 2, 1