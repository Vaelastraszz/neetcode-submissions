

func sortedArrayToBST(nums []int) *TreeNode {
    var buildTree func(nums []int) *TreeNode

    buildTree = func(nums []int) *TreeNode {
        if len(nums) == 0 {
            return nil
        }

        size := len(nums)

        left := 0
        right := size - 1
        mid := (left + right) / 2

        node := &TreeNode{
            Val: nums[mid],
        }

        node.Left = buildTree(nums[:mid])
        node.Right = buildTree(nums[mid+1:])

        return node
    }

    head := buildTree(nums)

    return head
}
