type TreeNode struct {
    Val int
    Left *TreeNode
    Right *TreeNode
}
func buildTree(preorder []int, inorder []int) *TreeNode {
    imap := make(map[int]int)
	for i, v := range(inorder){
		imap[v] = i
	}

	var build func(prel, prer, inl, inr int)*TreeNode

	build = func(prel, prer, inl, inr int)*TreeNode{
		if prel > prer {
    return nil
}
		rootval := preorder[prel]
		root := &TreeNode{Val:rootval}

		i := imap[rootval]

		leftsize := i -inl

		root.Left = build(prel+1, prel+leftsize, inl, i-1)
		root.Right = build(prel+leftsize+1, prer, i+1, inr)
		
		return root
	}
	
	root = build(0, len(preorder)-1, 0, len(inorder)-1)
	return root
}