package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// runSample draws n decisions at random (seeded) for checking the parser
// against the text by hand, and writes their dockets to sample.txt. Three
// quarters are uniformity decisions, whose fields the backtest uses most.
func runSample(dir string, n int, seed int64) error {
	ds, err := readDecisions(dir)
	if err != nil {
		return err
	}
	var uni, other []string
	for _, d := range ds {
		if uniformity(d) {
			uni = append(uni, d.Docket)
		} else {
			other = append(other, d.Docket)
		}
	}
	sort.Strings(uni)
	sort.Strings(other)
	rng := rand.New(rand.NewSource(seed))
	rng.Shuffle(len(uni), func(i, j int) { uni[i], uni[j] = uni[j], uni[i] })
	rng.Shuffle(len(other), func(i, j int) { other[i], other[j] = other[j], other[i] })
	k := min(len(uni), n*3/4)
	pick := append(append([]string(nil), uni[:k]...), other[:min(len(other), n-k)]...)
	sort.Strings(pick)
	path := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(path, []byte(strings.Join(pick, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d dockets (%d uniformity) to %s\n", len(pick), k, path)
	return nil
}
