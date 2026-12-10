package graphs

import (
	"container/heap"
	"fmt"
	"sort"
	"strings"

	"github.com/jack-barr3tt/gostuff/maps"
	"github.com/jack-barr3tt/gostuff/queue"
	"github.com/jack-barr3tt/gostuff/set"
	"github.com/jack-barr3tt/gostuff/slices"
)

type Edge struct {
	Node string
	Cost int
}

type Node struct {
	Name string
	Adj  set.Set[Edge]
}

type Graph struct {
	nodeIds map[string]*Node
	gen     func(n *Node) []Edge
}

func NewVirtualGraph(nodeGenerator func(n *Node) []Edge, origin string) Graph {
	node := &Node{Name: origin}

	nodeIds := make(map[string]*Node)
	nodeIds[origin] = node

	return Graph{nodeIds: nodeIds, gen: nodeGenerator}
}

func NewGraph(nodes []string, edges map[string][]Edge) (Graph, error) {
	nodeIds := make(map[string]*Node)
	for _, name := range nodes {
		nodeIds[name] = &Node{Name: name, Adj: set.FromSlice(edges[name])}
	}

	for nodeName, nodeEdges := range edges {
		if _, exists := nodeIds[nodeName]; !exists {
			return Graph{}, fmt.Errorf("edges defined for non-existent node: %s", nodeName)
		}
		for _, edge := range nodeEdges {
			if _, exists := nodeIds[edge.Node]; !exists {
				return Graph{}, fmt.Errorf("edge from %s references non-existent node: %s", nodeName, edge.Node)
			}
		}
	}

	return Graph{nodeIds: nodeIds}, nil
}

func NewEmptyGraph() Graph {
	return Graph{nodeIds: make(map[string]*Node)}
}

func (g Graph) AddNode(name string, edges []Edge) {
	if _, exists := g.nodeIds[name]; exists {
		g.nodeIds[name].Adj.Add(edges...)
	} else {
		g.nodeIds[name] = &Node{Name: name, Adj: set.FromSlice(edges)}
	}
}

func (g Graph) AddEdge(from, to string, cost int) error {
	fromNode, fromExists := g.nodeIds[from]
	_, toExists := g.nodeIds[to]

	if !fromExists || !toExists {
		return fmt.Errorf("one or both nodes do not exist: %s, %s", from, to)
	}

	fromNode.Adj.Add(Edge{Node: to, Cost: cost})
	return nil
}

func (g Graph) At(name string) (*Node, bool) {
	n, ok := g.nodeIds[name]
	if g.gen == nil {
		return n, ok
	}
	if ok && n.Adj.Size() == 0 {
		n.Adj = set.FromSlice(g.gen(n))
		for _, edge := range n.Adj.ToSlice() {
			if _, ok := g.nodeIds[edge.Node]; !ok {
				g.nodeIds[edge.Node] = &Node{Name: edge.Node}
			}
		}
	}
	return n, ok
}

// ShortestPath returns the shortest path from source to target using the A* algorithm.
// The heuristic function should return -1 if the node is not reachable.
// The heuristic function should return lower values for nodes that are more favorable.
func (g Graph) ShortestPath(source, target string, heuristic func(n Node) int) ([]string, int) {
	if _, ok := g.At(source); !ok {
		return nil, -1
	}

	pq := make(queue.PriorityQueue[string], 0)
	heap.Init(&pq)
	heap.Push(&pq, &queue.Item[string]{Value: source, Priority: 0})

	cameFrom := make(map[string]string)
	costSoFar := make(map[string]int)
	costSoFar[source] = 0

	costRemaining := make(map[string]int)
	costRemaining[source] = heuristic(*g.nodeIds[source])

	for pq.Len() > 0 {
		curr := heap.Pop(&pq).(*queue.Item[string]).Value
		if curr == target {
			return g.reconstructPath(cameFrom, target)
		}

		currNode, _ := g.At(curr)
		edges := currNode.Adj.ToSlice()
		sort.Slice(edges, func(i, j int) bool {
			if edges[i].Node == edges[j].Node {
				return edges[i].Cost < edges[j].Cost
			}
			return edges[i].Node < edges[j].Node
		})
		for _, edge := range edges {
			newCost := costSoFar[curr] + edge.Cost
			if _, ok := costSoFar[edge.Node]; (!ok || newCost < costSoFar[edge.Node]) && heuristic(*g.nodeIds[edge.Node]) != -1 {
				cameFrom[edge.Node] = curr
				costSoFar[edge.Node] = newCost
				costRemaining[edge.Node] = newCost + heuristic(*g.nodeIds[edge.Node])
				if !pq.Has(edge.Node) {
					item := &queue.Item[string]{Value: edge.Node, Priority: costRemaining[edge.Node]}
					heap.Push(&pq, item)
				}
			}
		}
	}

	return nil, -1
}

func (g Graph) reconstructPath(cameFrom map[string]string, current string) ([]string, int) {
	totalPath := []string{current}
	ok := true
	for {
		current, ok = cameFrom[current]
		if !ok {
			break
		}
		totalPath = append([]string{current}, totalPath...)
	}

	cost := 0
	for i := 0; i < len(totalPath)-1; i++ {
		currNode, _ := g.At(totalPath[i])
		for _, edge := range currNode.Adj.ToSlice() {
			if edge.Node == totalPath[i+1] {
				cost += edge.Cost
				break
			}
		}
	}

	return totalPath, cost
}

// AllShortestPaths returns all shortest paths from start to goal.
func (g Graph) AllShortestPaths(source, target string, heuristic func(n Node) int) ([][]string, int) {
	if _, ok := g.At(source); !ok {
		return nil, -1
	}

	pq := make(queue.PriorityQueue[string], 0)
	heap.Init(&pq)
	heap.Push(&pq, &queue.Item[string]{Value: source, Priority: 0})

	cameFrom := make(map[string][]string)
	costSoFar := make(map[string]int)
	costSoFar[source] = 0

	var allPaths [][]string
	minCost := -1

	for pq.Len() > 0 {
		curr := heap.Pop(&pq).(*queue.Item[string]).Value
		if curr == target {
			if minCost == -1 {
				minCost = costSoFar[curr]
			}
			if costSoFar[curr] == minCost {
				allPaths = append(allPaths, g.reconstructAllPaths(cameFrom, target)...)
			}
			continue
		}

		currNode, _ := g.At(curr)
		for _, edge := range currNode.Adj.ToSlice() {
			newCost := costSoFar[curr] + edge.Cost
			if _, ok := costSoFar[edge.Node]; (!ok || newCost < costSoFar[edge.Node]) && heuristic(*g.nodeIds[edge.Node]) != -1 {
				cameFrom[edge.Node] = []string{curr}
				costSoFar[edge.Node] = newCost
				priority := newCost + heuristic(*g.nodeIds[edge.Node])
				heap.Push(&pq, &queue.Item[string]{Value: edge.Node, Priority: priority})
			} else if newCost == costSoFar[edge.Node] {
				cameFrom[edge.Node] = append(cameFrom[edge.Node], curr)
			}
		}
	}

	allUniquePaths := make(map[string]bool)
	for _, path := range allPaths {
		allUniquePaths[strings.Join(path, "_")] = true
	}

	return slices.Map(func(v string) []string { return strings.Split(v, "_") }, maps.Keys(allUniquePaths)), minCost
}

func (g Graph) reconstructAllPaths(cameFrom map[string][]string, current string) [][]string {
	var paths [][]string
	var dfs func(path []string, node string)
	dfs = func(path []string, node string) {
		if len(cameFrom[node]) == 0 {
			paths = append(paths, append([]string{node}, path...))
			return
		}
		for _, prev := range cameFrom[node] {
			dfs(append([]string{node}, path...), prev)
		}
	}
	dfs([]string{}, current)

	return paths
}

// AllPaths returns all paths from source to target using depth-first search.
// Returns nil if source or target don't exist, or if no path exists.
func (g Graph) AllPaths(source, target string) [][]string {
	if _, ok := g.At(source); !ok {
		return nil
	}
	if _, ok := g.At(target); !ok {
		return nil
	}

	var paths [][]string
	visited := make(map[string]bool)
	path := make([]string, 0, 64) // Pre-allocate with reasonable capacity

	var dfs func()
	dfs = func() {
		current := path[len(path)-1]
		if current == target {
			pathCopy := make([]string, len(path))
			copy(pathCopy, path)
			paths = append(paths, pathCopy)
			return
		}

		visited[current] = true
		currNode, _ := g.At(current)
		for _, edge := range currNode.Adj.ToSlice() {
			if !visited[edge.Node] {
				path = append(path, edge.Node)
				dfs()
				path = path[:len(path)-1]
			}
		}
		visited[current] = false
	}

	path = append(path, source)
	dfs()
	return paths
}

func (g Graph) CountPaths(source, target string) int {
	if _, ok := g.At(source); !ok {
		return -1
	}
	if _, ok := g.At(target); !ok {
		return -1
	}

	dp := make(map[string]int)
	visited := make(map[string]bool)

	var dfs func(string) int
	dfs = func(node string) int {
		if node == target {
			return 1
		}

		if visited[node] {
			return 0
		}

		if count, exists := dp[node]; exists {
			return count
		}

		visited[node] = true
		count := 0

		currNode, _ := g.At(node)
		for _, edge := range currNode.Adj.ToSlice() {
			count += dfs(edge.Node)
		}

		visited[node] = false
		dp[node] = count
		return count
	}

	return dfs(source)
}

func (g Graph) DFT(start string, visit func(n Node)) {
	visited := make(map[string]bool)
	var dfs func(n *Node)
	dfs = func(n *Node) {
		if visited[n.Name] {
			return
		}
		visited[n.Name] = true
		visit(*n)
		for _, edge := range n.Adj.ToSlice() {
			nextNode, _ := g.At(edge.Node)
			dfs(nextNode)
		}
	}
	startNode, ok := g.At(start)
	if !ok {
		return
	}
	dfs(startNode)
}

func (g Graph) Connected(start string) []string {
	connected := map[string]bool{}
	g.DFT(start, func(n Node) {
		connected[n.Name] = true
	})
	return maps.Keys(connected)
}

func (g Graph) Subgraphs() []string {
	visited := map[string]bool{}
	nodeNames := maps.Keys(g.nodeIds)
	sort.Strings(nodeNames)

	for _, k := range nodeNames {
		visited[k] = false
	}

	starts := []string{}

	for _, k := range nodeNames {
		if !visited[k] {
			subgraphNodes := g.Connected(k)
			for _, nodeName := range subgraphNodes {
				visited[nodeName] = true
			}
			starts = append(starts, k)
		}
	}

	return starts
}

func (g Graph) GetNodes() []string {
	nodes := maps.Keys(g.nodeIds)
	sort.Strings(nodes)
	return nodes
}

func (g Graph) GetEdges(node string) []Edge {
	n, ok := g.At(node)
	if !ok {
		return []Edge{}
	}
	return n.Adj.ToSlice()
}
