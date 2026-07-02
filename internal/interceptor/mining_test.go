package interceptor

import (
	"testing"
	"time"
)

func calls(tools ...string) []Call {
	out := make([]Call, len(tools))
	for i, t := range tools {
		out[i] = Call{Tool: t, Args: map[string]any{}}
	}
	return out
}

func TestNgramExtraction3(t *testing.T) {
	seq := []string{"a", "b", "c", "d"}
	grams := ExtractNgrams(seq, 3)
	want := [][3]string{{"a", "b", "c"}, {"b", "c", "d"}}
	if len(grams) != 2 {
		t.Fatalf("grams = %d, want 2", len(grams))
	}
	for i, g := range grams {
		if g[0] != want[i][0] || g[1] != want[i][1] || g[2] != want[i][2] {
			t.Errorf("gram %d = %v, want %v", i, g, want[i])
		}
	}
}

func TestNgramNoPattern(t *testing.T) {
	if grams := ExtractNgrams([]string{"a", "b"}, 3); len(grams) != 0 {
		t.Errorf("grams from short sequence = %d, want 0", len(grams))
	}
}

func TestCrossSessionAccumulation(t *testing.T) {
	acc := NewAccumulator(3, 3) // n=3, threshold=3

	var ready []ReadyPattern
	for i := 0; i < 3; i++ {
		ready = acc.Add(Session{
			ID:    "sess",
			Calls: calls("fetch", "parse", "store"),
		})
	}
	if len(ready) != 1 {
		t.Fatalf("ready patterns = %d, want 1 at threshold", len(ready))
	}
	if got := ready[0].Tools; got[0] != "fetch" || got[1] != "parse" || got[2] != "store" {
		t.Errorf("pattern = %v", got)
	}
	if ready[0].Occurrences < 3 {
		t.Errorf("occurrences = %d, want >= 3", ready[0].Occurrences)
	}
}

func TestPatternThresholdNotMet(t *testing.T) {
	acc := NewAccumulator(3, 5)
	var ready []ReadyPattern
	for i := 0; i < 4; i++ {
		ready = acc.Add(Session{ID: "s", Calls: calls("a", "b", "c")})
	}
	if len(ready) != 0 {
		t.Errorf("pattern emitted below threshold")
	}
}

func TestPatternEmittedOnce(t *testing.T) {
	acc := NewAccumulator(3, 2)
	acc.Add(Session{ID: "s1", Calls: calls("a", "b", "c")})
	first := acc.Add(Session{ID: "s2", Calls: calls("a", "b", "c")})
	again := acc.Add(Session{ID: "s3", Calls: calls("a", "b", "c")})

	if len(first) != 1 {
		t.Fatalf("first emission = %d, want 1", len(first))
	}
	if len(again) != 0 {
		t.Error("pattern re-emitted after first trigger")
	}
}

func TestFeedbackWeightLowersThreshold(t *testing.T) {
	acc := NewAccumulator(3, 4)
	// Boost tools via feedback: each boosted tool reduces effective threshold.
	acc.Boost("a")
	acc.Boost("b")

	var emitted []ReadyPattern
	for i := 0; i < 3; i++ {
		emitted = append(emitted, acc.Add(Session{ID: "s", Calls: calls("a", "b", "c")})...)
	}
	if len(emitted) != 1 {
		t.Errorf("boosted pattern not emitted early (threshold 4, boosts 2, adds 3): %d emissions", len(emitted))
	}
}

func TestAggregatorSessionCompletion(t *testing.T) {
	agg := NewAggregator(50 * time.Millisecond)

	agg.Add("sess-1", Call{Tool: "a"})
	agg.Add("sess-1", Call{Tool: "b"})
	agg.Add("sess-2", Call{Tool: "x"})

	if done := agg.Completed(time.Now()); len(done) != 0 {
		t.Errorf("sessions completed prematurely: %d", len(done))
	}

	future := time.Now().Add(100 * time.Millisecond)
	done := agg.Completed(future)
	if len(done) != 2 {
		t.Fatalf("completed = %d, want 2", len(done))
	}
	for _, s := range done {
		if s.ID == "sess-1" && len(s.Calls) != 2 {
			t.Errorf("sess-1 calls = %d, want 2", len(s.Calls))
		}
	}

	// Completed sessions are drained.
	if again := agg.Completed(future.Add(time.Second)); len(again) != 0 {
		t.Error("sessions returned twice")
	}
}
