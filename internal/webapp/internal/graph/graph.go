package graph

type Node struct {
	Name    string
	Label   string
	Type    string
	Status  string
	Parents []*Node
}

type Element struct {
	Data map[string]string `json:"data"`
}

type Elements struct {
	Nodes []Element `json:"nodes"`
	Edges []Element `json:"edges"`
}

func Neighbourhood(nodes []*Node, name string) []*Node {
	idx := newIndex(nodes)
	if _, ok := idx.byName[name]; !ok {
		return nil
	}

	included := map[string]bool{}
	for member := range walk(name, idx.parentsOf) {
		included[member] = true
	}
	for member := range walk(name, idx.childrenOf) {
		included[member] = true
	}

	return subgraph(nodes, included)
}

type index struct {
	byName   map[string]*Node
	children map[string][]string
}

func newIndex(nodes []*Node) index {
	idx := index{
		byName:   make(map[string]*Node, len(nodes)),
		children: make(map[string][]string),
	}
	for _, node := range nodes {
		if _, exists := idx.byName[node.Name]; !exists {
			idx.byName[node.Name] = node
		}
		for _, parent := range node.Parents {
			idx.children[parent.Name] = append(idx.children[parent.Name], node.Name)
		}
	}
	return idx
}

func (idx index) parentsOf(current string) []string {
	var names []string
	if node, ok := idx.byName[current]; ok {
		for _, parent := range node.Parents {
			names = append(names, parent.Name)
		}
	}
	return names
}

func (idx index) childrenOf(current string) []string {
	return idx.children[current]
}

func subgraph(nodes []*Node, included map[string]bool) []*Node {
	result := []*Node{}
	for _, node := range nodes {
		if !included[node.Name] {
			continue
		}
		kept := &Node{
			Name:   node.Name,
			Label:  node.Label,
			Type:   node.Type,
			Status: node.Status,
		}
		for _, parent := range node.Parents {
			if included[parent.Name] {
				kept.Parents = append(kept.Parents, parent)
			}
		}
		result = append(result, kept)
	}
	return result
}

func walk(start string, next func(string) []string) map[string]bool {
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbour := range next(current) {
			if !seen[neighbour] {
				seen[neighbour] = true
				queue = append(queue, neighbour)
			}
		}
	}
	return seen
}

func BuildElements(nodes []*Node) Elements {
	elements := Elements{
		Nodes: []Element{},
		Edges: []Element{},
	}

	for _, node := range nodes {
		elements.Nodes = append(elements.Nodes, Element{
			Data: map[string]string{"id": node.Name, "label": node.Label, "type": node.Type, "status": node.Status},
		})
		for _, parent := range node.Parents {
			elements.Edges = append(elements.Edges, Element{
				Data: map[string]string{
					"id":     node.Name + "->" + parent.Name,
					"source": node.Name,
					"target": parent.Name,
				},
			})
		}
	}

	return elements
}
