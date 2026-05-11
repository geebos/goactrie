package actrie

type Node[T any] struct {
	children map[rune]*Node[T]
	fail     *Node[T]
	data     *[]T
	depth    int
}

type ACTrie[T any] struct {
	root  *Node[T]
	built bool
}

type Hit[T any] struct {
	Start int
	End   int
	Data  []T
}

func New[T any]() *ACTrie[T] {
	return &ACTrie[T]{
		root: &Node[T]{
			children: make(map[rune]*Node[T]),
		},
	}
}

func (t *ACTrie[T]) Add(pattern []rune, data ...T) {
	if t.built {
		panic("actrie: cannot add patterns after Build()")
	}
	node := t.root
	for _, r := range pattern {
		if node.children[r] == nil {
			node.children[r] = &Node[T]{
				children: make(map[rune]*Node[T]),
				depth:    node.depth + 1,
			}
		}
		node = node.children[r]
	}
	if node.data == nil {
		s := make([]T, 0, len(data))
		node.data = &s
	}
	*node.data = append(*node.data, data...)
}

func (t *ACTrie[T]) Build() {
	if t.built {
		return
	}
	queue := make([]*Node[T], 0)
	for _, child := range t.root.children {
		child.fail = t.root
		queue = append(queue, child)
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for r, child := range cur.children {
			fail := cur.fail
			for fail != nil && fail.children[r] == nil {
				fail = fail.fail
			}
			if fail == nil {
				child.fail = t.root
			} else {
				child.fail = fail.children[r]
			}
			queue = append(queue, child)
		}
	}
	t.built = true
}

func (t *ACTrie[T]) Search(text []rune) []Hit[T] {
	if !t.built {
		t.Build()
	}
	var hits []Hit[T]
	node := t.root
	for i, r := range text {
		for node != t.root && node.children[r] == nil {
			node = node.fail
		}
		if child := node.children[r]; child != nil {
			node = child
		} else {
			continue
		}
		for cur := node; cur != t.root; cur = cur.fail {
			if cur.data != nil {
				hits = append(hits, Hit[T]{
					Start: i - cur.depth + 1,
					End:   i + 1,
					Data:  *cur.data,
				})
			}
		}
	}
	return hits
}
