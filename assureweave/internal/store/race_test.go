// SPDX-License-Identifier: Apache-2.0
package store

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

// TestConcurrentBlobWrites checks that many goroutines writing overlapping
// and distinct blobs never corrupt the store and never duplicate-commit
// (run under -race). Content addressing makes identical writes idempotent.
func TestConcurrentBlobWrites(t *testing.T) {
	s := open(t)
	var wg sync.WaitGroup
	digests := make([]string, 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Half the writers share identical content (dedup path).
			payload := []byte(fmt.Sprintf("payload-%d", i%8))
			d, _, err := s.PutBlob(bytes.NewReader(payload), 1<<20)
			if err != nil {
				t.Errorf("put %d: %v", i, err)
				return
			}
			digests[i] = d
		}(i)
	}
	wg.Wait()
	// Every stored blob must verify.
	seen := map[string]bool{}
	for _, d := range digests {
		if d == "" {
			continue
		}
		if err := s.VerifyBlob(d); err != nil {
			t.Errorf("blob %s corrupt: %v", d, err)
		}
		seen[d] = true
	}
	if len(seen) != 8 {
		t.Fatalf("expected 8 distinct blobs, got %d", len(seen))
	}
}

// TestConcurrentJournalAppend ensures append+read under concurrency never
// yields a torn committed record for the writer's own run.
func TestConcurrentJournalAppend(t *testing.T) {
	s := open(t)
	r, err := s.CreateRun("racerun")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = r.WriteEvidence(fmt.Sprintf("OB-%02d", i), []byte(fmt.Sprintf(`{"i":%d}`, i)))
		}(i)
	}
	wg.Wait()
	committed, err := r.CommittedEvidence()
	if err != nil {
		t.Fatal(err)
	}
	if len(committed) != 16 {
		t.Fatalf("expected 16 committed nodes, got %d", len(committed))
	}
}
