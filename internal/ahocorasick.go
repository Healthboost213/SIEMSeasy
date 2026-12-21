package internal

type Node struct {
	children map[byte]*Node
	failure  *Node
	output   [][]byte
	isEnd    bool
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
// third pass builds double array trie

func BuildTree(words [][]byte) *Node {

	root := &Node{children: make(map[byte]*Node)}

	// convert all ascii from uppercase to lowercase
	for _, word := range words {
		for i, char := range word {
			if char >= 65 && char <= 90 {
				word[i] = char + 32
			}
		}
	}

	for _, word := range words {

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
		currentNode.output = append(currentNode.output, word)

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
			currentNode.children[char].output = append(currentNode.children[char].output, currentNode.children[char].failure.output...)
			queue.enqueue(currentNode.children[char])
		}
	}

}

func CompileDAT () {

}

func Search(root *Node, val []byte) [][]byte {

	for i, char := range val {
		if char >= 65 && char <= 90 {
			val[i] = char + 32
		}
	}

	var matches [][]byte

	currentNode := root
	for _, char := range val {

		exists := currentNode.children[char]
		for exists == nil && currentNode.failure != nil {
			currentNode = currentNode.failure
		}

		if exists != nil {
			currentNode = currentNode.children[char]
			matches = append(matches, currentNode.output...)
		}

	}

	return matches

}
