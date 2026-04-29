package main

import (
	"testing"
)

type Test struct {
	Name     string
	Unsorted []uint64
	Sorted   []uint64
}

var testCases = []Test{
	{Name: "empty",
		Unsorted: []uint64{},
		Sorted:   []uint64{},
	},
	{Name: "single",
		Unsorted: []uint64{1},
		Sorted:   []uint64{1},
	},
	{Name: "two_sorted",
		Unsorted: []uint64{1, 2},
		Sorted:   []uint64{1, 2},
	},
	{Name: "two_reversed",
		Unsorted: []uint64{2, 1},
		Sorted:   []uint64{1, 2},
	},
	{Name: "random_4",
		Unsorted: []uint64{654, 114, 25, 759},
		Sorted:   []uint64{25, 114, 654, 759},
	},
	{Name: "random_8",
		Unsorted: []uint64{281, 250, 228, 142, 754, 104, 692, 758},
		Sorted:   []uint64{104, 142, 228, 250, 281, 692, 754, 758},
	},
	{Name: "random_16",
		Unsorted: []uint64{913, 558, 89, 604, 432, 32, 30, 95, 223, 238, 517, 616, 27, 574, 203, 733},
		Sorted:   []uint64{27, 30, 32, 89, 95, 203, 223, 238, 432, 517, 558, 574, 604, 616, 733, 913},
	},
	{Name: "sorted_asc_16",
		Unsorted: []uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		Sorted:   []uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	},
	{Name: "sorted_desc_16",
		Unsorted: []uint64{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
		Sorted:   []uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	},
	{Name: "all_same_8",
		Unsorted: []uint64{7, 7, 7, 7, 7, 7, 7, 7},
		Sorted:   []uint64{7, 7, 7, 7, 7, 7, 7, 7},
	},
	{Name: "two_values_8",
		Unsorted: []uint64{1, 0, 1, 0, 1, 0, 1, 0},
		Sorted:   []uint64{0, 0, 0, 0, 1, 1, 1, 1},
	},
	{Name: "one_swap_16",
		Unsorted: []uint64{0, 1, 2, 12, 4, 5, 6, 7, 8, 9, 10, 11, 3, 13, 14, 15},
		Sorted:   []uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	},
	{Name: "heavy_dupes_16",
		Unsorted: []uint64{5, 5, 4, 3, 1, 3, 4, 2, 0, 1, 5, 3, 2, 2, 1, 1},
		Sorted:   []uint64{0, 1, 1, 1, 1, 2, 2, 2, 3, 3, 3, 4, 4, 5, 5, 5},
	},
	{Name: "large_values_8",
		Unsorted: []uint64{18446744073709551615, 18446744073709551614, 18446744073709551515, 0, 1, 18446744073709551565, 42, 18446744073709550616},
		Sorted:   []uint64{0, 1, 42, 18446744073709550616, 18446744073709551515, 18446744073709551565, 18446744073709551614, 18446744073709551615},
	},
}


func runSortTest(t *testing.T, sortFunc func([]uint64)) {
	t.Helper()
	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			input := make([]uint64, len(tc.Unsorted))
			copy(input, tc.Unsorted)
			sortFunc(input)
			if len(input) != len(tc.Sorted) {
				t.Fatalf("length mismatch: got %d, want %d", len(input), len(tc.Sorted))
			}
			for i := range input {
				if input[i] != tc.Sorted[i] {
					t.Fatalf("index %d: got %d, want %d", i, input[i], tc.Sorted[i])
				}
			}
		})
	}
}

func TestSortSelection(t *testing.T)       { runSortTest(t, SortSelection) }
// func TestSortDoubleSelection(t *testing.T)  { runSortTest(t, SortDoubleSelection) }
// func TestSortInsertion(t *testing.T)        { runSortTest(t, SortInsertion) }
// func TestSortBinaryInsertion(t *testing.T)  { runSortTest(t, SortBinaryInsertion) }
// func TestSortBubble(t *testing.T)           { runSortTest(t, SortBubble) }
// func TestSortShaker(t *testing.T)           { runSortTest(t, SortShaker) }
// func TestSortQuick(t *testing.T)            { runSortTest(t, SortQuick) }
// func TestSortMerge(t *testing.T)            { runSortTest(t, SortMerge) }
func TestSortHeap(t *testing.T)             { runSortTest(t, SortHeap) }
// func TestSortComb(t *testing.T)             { runSortTest(t, SortComb) }
// func TestSortShell(t *testing.T)            { runSortTest(t, SortShell) }
// func TestSortRadixLSD(t *testing.T)         { runSortTest(t, SortRadixLSD) }
// func TestSortRadixMSD(t *testing.T)         { runSortTest(t, SortRadixMSD) }
// func TestSortBucket(t *testing.T)           { runSortTest(t, SortBucket) }
// func TestSortCounting(t *testing.T)         { runSortTest(t, SortCounting) }
// func TestSortPancake(t *testing.T)          { runSortTest(t, SortPancake) }
// func TestSortGravity(t *testing.T)          { runSortTest(t, SortGravity) }
// func TestSortSpaghetti(t *testing.T)        { runSortTest(t, SortSpaghetti) }
// func TestSortBogo(t *testing.T)             { runSortTest(t, SortBogo) }