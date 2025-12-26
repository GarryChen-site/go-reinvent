package reHttp

import (
	"fmt"
	"slices"
	"strings"
)

type node struct {
	pattern  string
	part     string
	children []*node
	isWild   bool
}

func (n *node) String() string {
	return fmt.Sprintf("node{pattern=%s, part=%s, isWild=%t}", n.pattern, n.part, n.isWild)
}

func (n *node) insert(pattern string, parts []string, height int) {
	if len(parts) == height {
		n.pattern = pattern
		return
	}

	part := parts[height]
	child := n.matchChild(part)
	if child == nil {
		child = &node{
			part:   part,
			isWild: part[0] == ':' || part[0] == '*',
		}
		n.children = append(n.children, child)
	}
	child.insert(pattern, parts, height+1)
}

func (n *node) search(parts []string, height int) *node {
	if len(parts) == height || strings.HasPrefix(n.part, "*") {
		if n.pattern == "" {
			return nil
		}
		return n
	}

	part := parts[height]
	children := n.matchChildren(part)

	for _, child := range children {
		result := child.search(parts, height+1)
		if result != nil {
			return result
		}
	}
	return nil
}

func (n *node) travel(list *[]*node) {
	if n.pattern != "" {
		*list = append(*list, n)
	}
	for _, child := range n.children {
		child.travel(list)
	}
}

func (n *node) matchChild(part string) *node {
	// Go 1.21+: Use slices.IndexFunc
	idx := slices.IndexFunc(n.children, func(child *node) bool {
		return child.part == part || child.isWild
	})
	if idx == -1 {
		return nil
	}
	return n.children[idx]
}

func (n *node) matchChildren(part string) []*node {
	// Go 1.21+: Use slices.Collect with slices.Values iterator pattern
	return slices.Collect(func(yield func(*node) bool) {
		for _, child := range n.children {
			if child.part == part || child.isWild {
				if !yield(child) {
					return
				}
			}
		}
	})
}
