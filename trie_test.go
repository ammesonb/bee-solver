package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd(t *testing.T) {
	trie := makeTrie(t)

	assert.Equal(
		t,
		&Letter{
			Mask:     ToBit('a') | ToBit('b'),
			TreeMask: ToBit('a') | ToBit('b') | ToBit('d') | ToBit('r') | ToBit('t'),
			Letters: []*Letter{
				{
					Char:     'a',
					Mask:     ToBit('d') | TERMINAL,
					TreeMask: ToBit('d'),
					Letters: []*Letter{
						{
							Char:     'd',
							Mask:     TERMINAL,
							TreeMask: 0,
							Letters:  []*Letter{},
						},
					},
				},
				{
					Char:     'b',
					Mask:     ToBit('a'),
					TreeMask: ToBit('a') | ToBit('r') | ToBit('t'),
					Letters: []*Letter{
						{
							Char:     'a',
							Mask:     ToBit('r') | ToBit('t'),
							TreeMask: ToBit('r') | ToBit('t'),
							Letters: []*Letter{
								{
									Char:     'r',
									Mask:     TERMINAL,
									TreeMask: 0,
									Letters:  []*Letter{},
								},
								{
									Char:     't',
									Mask:     TERMINAL,
									TreeMask: 0,
									Letters:  []*Letter{},
								},
							},
						},
					},
				},
			},
		},
		trie,
	)
}

func makeTrie(t *testing.T) *Letter {
	t.Helper()

	trie := &Letter{}
	trie.Add("bat")
	trie.Add("bar")
	trie.Add("ad")
	trie.Add("a")

	return trie
}

func bitsToBytes(chars string, word bool) []byte {
	mask := uint32(0)
	for _, char := range chars {
		mask |= ToBit(char)
	}
	if word {
		mask |= TERMINAL
	}
	return ToBytes(mask)
}

func TestSerialize(t *testing.T) {
	trie := makeTrie(t)

	serialized := trie.Serialize()
	parts := [][]byte{
		// root node has "AB", non-terminal
		bitsToBytes("ab", false),
		// "a" node has "d", terminal
		bitsToBytes("d", true),
		// "b" node has "a", non-terminal
		bitsToBytes("a", false),
		// "ad" node empty, terminal
		bitsToBytes("", true),
		// "ba" node has "rt", non-terminal
		bitsToBytes("rt", false),
		// "bar" and "bat" nodes empty, terminal
		bitsToBytes("", true),
		bitsToBytes("", true),
	}
	expected := make([]byte, 0)
	for _, part := range parts {
		expected = append(expected, part...)
	}
	assert.Equal(t, expected, serialized)
}

func TestLoad(t *testing.T) {
	trie := makeTrie(t)
	serialized := trie.Serialize()
	trie2 := &Letter{}
	trie2.Load(serialized)
	assert.Equal(t, trie, trie2)
}

func TestMatch(t *testing.T) {
	trie := makeTrie(t)
	matches := trie.Match('a', ToMask("ab"), "", false)
	assert.Equal(t, []string{"a"}, matches)

	matches = trie.Match('a', ToMask("da"), "", false)
	assert.Equal(t, []string{"a", "ad"}, matches)

	matches = trie.Match('a', ToMask("rabt"), "", false)
	assert.Equal(t, []string{"a", "bar", "bat"}, matches)
}
