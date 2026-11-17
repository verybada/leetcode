package deleteduplicates

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteDuplicates(head *ListNode) *ListNode {
	dummy := &ListNode{Next: head}

	prev := dummy
	current := prev.Next
	for current != nil && current.Next != nil {
		if current.Val == current.Next.Val {
			for current.Next != nil && current.Val == current.Next.Val {
				current = current.Next
			}

			prev.Next = current.Next
		} else {
			prev = current
		}

		current = current.Next
	}

	return dummy.Next
}
