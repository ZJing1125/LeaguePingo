package core

import (
	"sync"
	"testing"
)

func TestReviewStoreScopeAndImmutableCopies(t *testing.T) {
	var store LiveReviewStore
	for _, id := range []int64{0, 1, 2} {
		store.Publish(4, id, &LiveReviewSummary{AllyPushChampions: []int{103}})
		if store.Load(5, id) != nil || store.Load(4, id+1) != nil {
			t.Fatal("crossed scopes")
		}
		if id == 0 && store.Load(4, id) != nil {
			t.Fatal("unscoped result")
		}
	}
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			for j := range 500 {
				switch i {
				case 0:
					store.Publish(4, 2, &LiveReviewSummary{AllyPushChampions: []int{103}})
				case 1:
					store.Publish(4, 3, &LiveReviewSummary{AllyPushChampions: []int{222}})
				default:
					if s := store.Load(4, 2); s != nil {
						if s.AllyPushChampions[0] != 103 {
							t.Errorf("foreign or mutated snapshot at %d", j)
							return
						}
						s.AllyPushChampions[0] = 0
					}
				}
			}
		})
	}
	wg.Wait()
}
