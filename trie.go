package main

import (
	"math/bits"
	"os"
	"slices"
)

const TERMINAL = 1 << 26

type Letter struct {
	// Which characters directly follow this one, excluding current
	Mask uint32
	// Which characters are found ANYWHERE below this one, also excluding current
	TreeMask uint32
	// Which character is at this level
	Char rune
	// Descendants of this node
	Letters []*Letter
}

// Add letters to this node
func (l *Letter) Add(letters string) {
	// Mark terminal if this is the last letter, and skip recursion
	if len(letters) == 0 {
		l.Mask |= TERMINAL
		return
	}

	// Mark this node's tree as containing each letter in the string
	for _, letter := range letters {
		l.TreeMask |= ToBit(letter)
	}

	// Have we seen the first letter in this string before?
	nextBit := ToBit(rune(letters[0]))
	seen := l.Mask&nextBit > 0
	// Mark the letter as a descendant
	l.Mask |= nextBit

	// See how many letters we've already seen, before this one
	idx := BitsBefore(l.Mask, nextBit)

	// Initialize a node for the next letter if necessary
	if !seen {
		// Masks must NOT contain the current letter, since the descendant letters array
		// doesn't NECESSARILY contain it
		letter := &Letter{Mask: 0, TreeMask: 0, Char: rune(letters[0]), Letters: make([]*Letter, 0)}
		if idx >= len(l.Letters) {
			l.Letters = append(l.Letters, letter)
		} else {
			l.Letters = slices.Insert(l.Letters, idx, letter)
		}
	}

	// Recurse with additional letters (if any), otherwise mark the node as terminal
	if len(letters) > 1 {
		l.Letters[idx].Add(letters[1:])
	} else {
		l.Letters[idx].Mask |= TERMINAL
	}
}

// IsWord returns true if this node is a valid word
func (l *Letter) IsWord() bool {
	return l.Mask&TERMINAL > 0
}

// MatchLetters finds any descendant paths containing at most the letters in the puzzle
func (l *Letter) Match(center rune, puzzle uint32, prefix string, valid bool) []string {
	matches := make([]string, 0)
	valid = valid || center == l.Char
	// If center letter not in prefix, this node, nor any descendants,
	// then there will not be any matches in this whole tree.
	if !valid && (l.TreeMask&ToBit(center) == 0) {
		return matches
	}

	// Since this or a descendent are valid words, we can
	// add this character to the prefix immediately,
	// but skip the null root
	if l.Char != 0 {
		prefix += string(l.Char)
	}

	// Add this word if valid and terminal
	if valid && l.IsWord() {
		matches = append(matches, prefix)
	}

	matchLetter := func(pos int, val uint32, set bool) bool {
		if set {
			// Since letters is a sparse array, the index is the number of letters prior to this one
			matches = append(matches, l.Letters[BitsBefore(l.Mask, val)].Match(center, puzzle, prefix, valid)...)
		}

		return false
	}

	IterMask(puzzle&l.Mask, matchLetter)
	return matches
}

func (l *Letter) Serialize() []byte {
	data := make([]byte, 0)
	letters := append([]*Letter{}, l)

	for len(letters) > 0 {
		letter := letters[0]
		letters = letters[1:]
		data = append(data, ToBytes(letter.Mask)...)
		letters = append(letters, letter.Letters...)
	}

	return data
}

func (l *Letter) Save(file string) error {
	return os.WriteFile(file, l.Serialize(), 0644)
}

// Load updates the trie from a serialized file
func (l *Letter) Load(data []byte) {
	type loadInput struct {
		letter *Letter
		parent *Letter
	}
	todo := []*Letter{l}

	for len(todo) > 0 {
		letter := todo[0]

		// First 32 bits are the mask for this node
		letter.Mask = FromBytes(data[:4])

		// Exclude the terminal bit for purposes of recursion, since it does not represent a valid letter
		mask := letter.Mask & (TERMINAL - 1)
		// which also determines the number of letters descended from this one
		letters := bits.OnesCount32(mask)
		letter.Letters = make([]*Letter, letters)

		found := 0
		// Now we need to figure out which letters this mask represents, and associate them to the current node
		addLetter := func(idx int, _ uint32, set bool) bool {
			if set {
				newLetter := &Letter{Char: FromIndex(idx)}
				letter.Letters[found] = newLetter

				// add letter to end of list to continue iteration
				todo = append(todo, newLetter)
				found++
			}

			// stop once we have found all the bits
			return found == letters
		}
		IterMask(mask, addLetter)

		if len(todo) > 1 {
			data = data[4:]
			todo = todo[1:]
		} else {
			break
		}
	}

	l.setTreeMask()
}

func (l *Letter) setTreeMask() {
	// Direct descendants are always included, but not the terminal bit
	l.TreeMask = l.Mask & (TERMINAL - 1)
	for _, letter := range l.Letters {
		// Depth-first, so child discovers all letters in its tree
		letter.setTreeMask()
		// Add any additional letters found anywhere in the tree
		l.TreeMask |= letter.TreeMask
	}
}
