package internal

import "errors"

type Node struct {
	children  map[byte]*Node
	failure   *Node
	outputIDs []int32
	isEnd     bool
}

type linearQueue struct {
	queue []*Node
	head  int32
	tail  int32
}

// fifo queue for BFS
// DO NOT USE OUTSIDE OF THIS PACKAGE

func initialiseQueue(maxnodes int) *linearQueue {
	q := linearQueue{
		queue: make([]*Node, 0, maxnodes),
		head:  0,
		tail:  -1,
	}
	return &q
}

func (q *linearQueue) enqueue(value *Node) {
	q.queue = append(q.queue, value)
	q.tail++
}

func (q *linearQueue) dequeue() *Node {
	if q.head > q.tail {
		return &Node{}
	} else {
		node := q.queue[q.head]
		q.head++
		return node
	}
}
func (q *linearQueue) isEmpty() bool {
	if q.head > q.tail {
		return true
	}
	return false
}

// main aho-corasick code
// three pass fsm compiler

// first pass for building trie
// second pass builds failure links
// third pass builds compile

func BuildTree(words [][]byte, ruleIDs [][]int32) *Node {

	root := &Node{children: make(map[byte]*Node)}

	// convert all ascii from uppercase to lowercase
	for _, word := range words {
		for i, char := range word {
			if char >= 65 && char <= 90 {
				word[i] = char + 32
			}
		}
	}

	for i, word := range words {

		currentNode := root

		if len(word) == 0 {
			continue
		}

		for _, char := range word {
			exists := currentNode.children[char]
			if exists == nil {
				currentNode.children[char] = &Node{children: make(map[byte]*Node)}
				currentNode = currentNode.children[char]
			} else {
				currentNode = currentNode.children[char]
			}
		}

		currentNode.isEnd = true
		currentNode.outputIDs = append(currentNode.outputIDs, ruleIDs[i]...)
	}

	return root

}

func BuildFailure(root *Node, maxNodes int) {

	queue := initialiseQueue(maxNodes + 1)

	for char, _ := range root.children {
		root.children[char].failure = root
		queue.enqueue(root.children[char])
	}

	for !(queue.isEmpty()) {

		currentNode := queue.dequeue()

		for char, _ := range currentNode.children {
			fallback := currentNode.failure
			var foundLink *Node
			for fallback != nil {
				exists := fallback.children[char]
				if exists != nil {
					foundLink = exists
					break
				}
				if fallback.failure == nil {
					foundLink = root
					break
				} else {
					fallback = fallback.failure
				}
			}
			currentNode.children[char].failure = foundLink
			currentNode.children[char].outputIDs = append(currentNode.children[char].outputIDs, currentNode.children[char].failure.outputIDs...)
			queue.enqueue(currentNode.children[char])
		}
	}

}

// DAT related code

type DoubleArrayTrie struct {
	base    []int32
	check   []int32
	failure []int32

	outputID     []int32
	outputOffset []int32
	outputLength []int32
}

func (dat *DoubleArrayTrie) growSlices() {

	newBase := make([]int32, len(dat.base)*2)
	copy(newBase, dat.base)
	dat.base = newBase

	newCheck := make([]int32, len(dat.check)*2)
	copy(newCheck, dat.check)
	dat.check = newCheck

	newFailure := make([]int32, len(dat.failure)*2)
	copy(newFailure, dat.failure)
	dat.failure = newFailure

	newOffset := make([]int32, len(dat.outputOffset)*2)
	copy(newOffset, dat.outputOffset)
	dat.outputOffset = newOffset

	newLength := make([]int32, len(dat.outputLength)*2)
	copy(newLength, dat.outputLength)
	dat.outputLength = newLength

}

func CompileDAT(root *Node, maxNodes int) (*DoubleArrayTrie, error) {

	// initialise arrays
	var dat DoubleArrayTrie

	dat.base = make([]int32, 8192)
	dat.check = make([]int32, 8192)
	dat.failure = make([]int32, 8192)

	dat.outputOffset = make([]int32, 8192)
	dat.outputLength = make([]int32, 8192)
	dat.outputID = make([]int32, 0, 16384)

	// initialise queue and nodeIndexLinker
	nodeIndexLinker := make(map[*Node]int32)
	queue := initialiseQueue(maxNodes)

	// index 0 reserved. root placed at index 1.
	dat.base[1] = 0
	dat.check[1] = -1
	queue.enqueue(root)
	nodeIndexLinker[root] = 1

	// bfs placement
	for !queue.isEmpty() {

		currentNode := queue.dequeue()
		currentNodeIndex := nodeIndexLinker[currentNode]

		dat.outputOffset[currentNodeIndex] = int32(len(dat.outputID))
		dat.outputLength[currentNodeIndex] = int32(len(currentNode.outputIDs))
		dat.outputID = append(dat.outputID, currentNode.outputIDs...)

		if len(currentNode.children) == 0 {
			continue
		}

		baseOffset := int32(2)
		for {
			valid := true
			for char := range currentNode.children {
				childNodeIndex := baseOffset + int32(char)
				for childNodeIndex >= int32(len(dat.check)) {
					dat.growSlices()
				}
				if dat.check[childNodeIndex] != 0 {
					valid = false
					break
				}
			}
			if !valid {
				baseOffset++
			} else {
				break
			}
		}

		dat.base[currentNodeIndex] = baseOffset
		for char, node := range currentNode.children {
			childNodeIndex := baseOffset + int32(char)
			dat.check[childNodeIndex] = currentNodeIndex
			nodeIndexLinker[node] = childNodeIndex
			queue.enqueue(node)
		}
	}

	// failure link
	var ok bool
	for node, index := range nodeIndexLinker {
		if nodeIndexLinker[node] != 1 {
			dat.failure[index], ok = nodeIndexLinker[node.failure]
			if !ok {
				return nil, errors.New("double array trie compilation failed")
			}
		} else {
			dat.failure[index] = -1
		}
	}

	return &dat, nil

}

func search(root *Node, val []byte) []int32 {

	for i, char := range val {
		if char >= 65 && char <= 90 {
			val[i] = char + 32
		}
	}

	var matches []int32

	currentNode := root
	for _, char := range val {

		exists := currentNode.children[char]
		for exists == nil && currentNode.failure != nil {
			currentNode = currentNode.failure
		}

		if exists != nil {
			currentNode = currentNode.children[char]
			matches = append(matches, currentNode.outputIDs...)
		}

	}

	return matches

}

func (dat *DoubleArrayTrie) SearchDat(val []byte, matches []int32) []int32 {

	matches = matches[:0]

	for i, char := range val {
		if char >= 65 && char <= 90 {
			val[i] = char + 32
		}
	}

	currentNodeIndex := int32(1)
	for _, char := range val {
		childNodeIndex := dat.base[currentNodeIndex] + int32(char)
		for (childNodeIndex >= int32(len(dat.check)) || dat.check[childNodeIndex] != currentNodeIndex) && dat.failure[currentNodeIndex] != -1 {
			currentNodeIndex = dat.failure[currentNodeIndex]
			childNodeIndex = dat.base[currentNodeIndex] + int32(char)
		}

		if childNodeIndex >= int32(len(dat.check)) {
			continue
		}

		if dat.check[childNodeIndex] == currentNodeIndex {
			currentNodeIndex = childNodeIndex
			offset := dat.outputOffset[currentNodeIndex]
			length := dat.outputLength[currentNodeIndex]
			matches = append(matches, dat.outputID[offset:offset+length]...)
		}
	}

	return matches

}
