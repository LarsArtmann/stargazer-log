package stars

import (
	"testing"
	"time"
)

// viewsSnapshot builds the census the view tests read: two starred
// repositories (one with two events, one with one) swept at dec3.
func viewsSnapshot() *Snapshot {
	dec1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	dec2 := time.Date(2026, 12, 2, 11, 30, 0, 0, time.UTC)
	dec3 := time.Date(2026, 12, 3, 9, 15, 0, 0, time.UTC)

	return &Snapshot{
		Owner:     "larsartmann",
		FetchedAt: dec3,
		Repos: []Repo{
			{Name: "larsartmann/one", Stars: 2},
			{Name: "larsartmann/two", Stars: 1},
		},
		Stars: []Star{
			{Repo: "larsartmann/one", Login: "grace", At: dec2},
			{Repo: "larsartmann/one", Login: "ada", At: dec1},
			{Repo: "larsartmann/two", Login: "ada", At: dec3},
		},
	}
}

func TestSnapshot_StarCountCountsEvents(t *testing.T) {
	t.Parallel()

	if got := viewsSnapshot().StarCount(); got != 3 {
		t.Errorf("StarCount() = %d, want 3", got)
	}
}

func TestSnapshot_StargazersAreUniqueAndSorted(t *testing.T) {
	t.Parallel()

	got := viewsSnapshot().Stargazers()
	want := []Login{"ada", "grace"}
	if len(got) != len(want) {
		t.Fatalf("Stargazers() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Stargazers()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSnapshot_LatestReturnsNewestEvent(t *testing.T) {
	t.Parallel()

	dec3 := time.Date(2026, 12, 3, 9, 15, 0, 0, time.UTC)

	got, ok := viewsSnapshot().Latest()
	if !ok || got.Login != "ada" || got.Repo != "larsartmann/two" || !got.At.Equal(dec3) {
		t.Errorf("Latest() = %v, %v; want ada starring larsartmann/two at %v", got, ok, dec3)
	}
}

func TestSnapshot_LatestOfEmptySnapshotIsAbsent(t *testing.T) {
	t.Parallel()

	if _, ok := (&Snapshot{}).Latest(); ok {
		t.Error("Latest() of an empty snapshot reported an event")
	}
}

func TestSnapshot_RecentReturnsNewestFirst(t *testing.T) {
	t.Parallel()

	dec2 := time.Date(2026, 12, 2, 11, 30, 0, 0, time.UTC)
	dec3 := time.Date(2026, 12, 3, 9, 15, 0, 0, time.UTC)

	got := viewsSnapshot().Recent(2)
	if len(got) != 2 {
		t.Fatalf("Recent(2) returned %d events, want 2", len(got))
	}
	if got[0].At != dec3 || got[1].At != dec2 {
		t.Errorf("Recent(2) = %v, want the two newest events", got)
	}
}

func TestSnapshot_RecentOverTheLengthReturnsEverything(t *testing.T) {
	t.Parallel()

	if got := viewsSnapshot().Recent(10); len(got) != 3 {
		t.Errorf("Recent(10) returned %d events, want 3", len(got))
	}
}

func TestSnapshot_SummariesRollUpPerRepo(t *testing.T) {
	t.Parallel()

	dec2 := time.Date(2026, 12, 2, 11, 30, 0, 0, time.UTC)

	got := viewsSnapshot().Summaries()
	if len(got) != 2 {
		t.Fatalf("Summaries() = %v, want one summary per starred repository", got)
	}

	first := got[0]
	if first.Repo != "larsartmann/one" || first.Count != 2 {
		t.Errorf("Summaries()[0] = %v; want larsartmann/one with 2 events", first)
	}
	if first.GitHubCount != 2 {
		t.Errorf("Summaries()[0].GitHubCount = %d, want GitHub's own 2", first.GitHubCount)
	}
	if first.Latest != dec2 {
		t.Errorf("Summaries()[0].Latest = %v, want %v", first.Latest, dec2)
	}
	wantStargazers := []Login{"ada", "grace"}
	for i := range wantStargazers {
		if first.Stargazers[i] != wantStargazers[i] {
			t.Errorf("Summaries()[0].Stargazers[%d] = %q, want %q", i, first.Stargazers[i], wantStargazers[i])
		}
	}

	if got[1].Repo != "larsartmann/two" || got[1].Count != 1 {
		t.Errorf("Summaries()[1] = %v; want larsartmann/two with 1 event", got[1])
	}
}

func TestSnapshot_SummariesKeepEventsFromMissingRepositories(t *testing.T) {
	t.Parallel()

	dec1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	dec2 := time.Date(2026, 12, 2, 11, 30, 0, 0, time.UTC)

	orphan := &Snapshot{
		Repos: []Repo{{Name: "larsartmann/kept", Stars: 1}},
		Stars: []Star{
			{Repo: "larsartmann/deleted", Login: "ada", At: dec1},
			{Repo: "larsartmann/kept", Login: "grace", At: dec2},
		},
	}

	got := orphan.Summaries()
	if len(got) != 2 {
		t.Fatalf("Summaries() = %v, want the kept repository and the deleted one's events", got)
	}

	if got[0].Repo != "larsartmann/deleted" || got[0].GitHubCount != 0 || got[0].Count != 1 {
		t.Errorf("Summaries()[0] = %v; want the orphan event's repository with count 0", got[0])
	}
}
