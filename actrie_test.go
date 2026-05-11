package actrie

import (
	"reflect"
	"testing"
)

func TestSinglePattern(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("hello"), "greeting")
	hits := trie.Search([]rune("hello world"))
	want := []Hit[string]{{Start: 0, End: 5, Data: []string{"greeting"}}}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestOverlappingPatterns(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("he"), "pronoun")
	trie.Add([]rune("she"), "pronoun2")
	hits := trie.Search([]rune("she"))
	want := []Hit[string]{
		{Start: 0, End: 3, Data: []string{"pronoun2"}},
		{Start: 1, End: 3, Data: []string{"pronoun"}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestNestedPatterns(t *testing.T) {
	trie := New[int]()
	trie.Add([]rune("a"), 1)
	trie.Add([]rune("ab"), 2)
	trie.Add([]rune("abc"), 3)
	hits := trie.Search([]rune("abc"))
	want := []Hit[int]{
		{Start: 0, End: 1, Data: []int{1}},
		{Start: 0, End: 2, Data: []int{2}},
		{Start: 0, End: 3, Data: []int{3}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestMultipleMatches(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("ab"), "ab")
	trie.Add([]rune("bc"), "bc")
	hits := trie.Search([]rune("abc"))
	want := []Hit[string]{
		{Start: 0, End: 2, Data: []string{"ab"}},
		{Start: 1, End: 3, Data: []string{"bc"}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestNoMatch(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("abc"), "found")
	hits := trie.Search([]rune("xyz"))
	if len(hits) != 0 {
		t.Fatalf("expected 0 hits, got %d", len(hits))
	}
}

func TestEmptyPattern(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune(""), "empty")
	hits := trie.Search([]rune("abc"))
	if len(hits) != 0 {
		t.Fatalf("expected 0 hits for empty pattern, got %d", len(hits))
	}
}

func TestEmptyText(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("abc"), "found")
	hits := trie.Search([]rune(""))
	if len(hits) != 0 {
		t.Fatalf("expected 0 hits for empty text, got %d", len(hits))
	}
}

func TestDuplicatePatterns(t *testing.T) {
	trie := New[int]()
	trie.Add([]rune("ab"), 1)
	trie.Add([]rune("ab"), 2)
	hits := trie.Search([]rune("ab"))
	want := []Hit[int]{
		{Start: 0, End: 2, Data: []int{1, 2}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestUnicodePatterns(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("日本語"), "japanese")
	hits := trie.Search([]rune("日本語のテスト"))
	want := []Hit[string]{
		{Start: 0, End: 3, Data: []string{"japanese"}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestAutoBuild(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("test"), "data")
	// No explicit Build() call — Search should build automatically
	hits := trie.Search([]rune("test"))
	if len(hits) != 1 {
		t.Fatalf("expected 1 hit, got %d", len(hits))
	}
	if hits[0].Start != 0 || hits[0].End != 4 {
		t.Fatalf("got start=%d end=%d, want start=0 end=4", hits[0].Start, hits[0].End)
	}
}

func TestAddAfterBuildPanics(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("test"))
	trie.Build()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when adding after Build()")
		}
	}()
	trie.Add([]rune("another"))
}

func TestNoDataPattern(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("test"))
	hits := trie.Search([]rune("test"))
	want := []Hit[string]{
		{Start: 0, End: 4, Data: []string{}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

func TestLargeText(t *testing.T) {
	trie := New[string]()
	trie.Add([]rune("needle"), "found")
	haystack := make([]rune, 100000)
	copy(haystack[50000:], []rune("needle"))
	hits := trie.Search(haystack)
	if len(hits) != 1 {
		t.Fatalf("expected 1 hit, got %d", len(hits))
	}
	if hits[0].Start != 50000 || hits[0].End != 50006 {
		t.Fatalf("got start=%d end=%d", hits[0].Start, hits[0].End)
	}
}

func TestFailureLinkChain(t *testing.T) {
	// Patterns: "a", "ba", "cba" — all match in "cba"
	trie := New[int]()
	trie.Add([]rune("a"), 1)
	trie.Add([]rune("ba"), 2)
	trie.Add([]rune("cba"), 3)
	hits := trie.Search([]rune("cba"))
	want := []Hit[int]{
		{Start: 0, End: 3, Data: []int{3}},
		{Start: 1, End: 3, Data: []int{2}},
		{Start: 2, End: 3, Data: []int{1}},
	}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}
