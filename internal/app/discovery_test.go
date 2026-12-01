package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mosaseka/Discord_ResearchBriefBot/internal/article"
)

type fakeResearchPlanner func(context.Context, time.Time, time.Time) ([]string, error)

func (f fakeResearchPlanner) ResearchTerms(ctx context.Context, since, until time.Time) ([]string, error) {
	return f(ctx, since, until)
}

type fakeResearchSearch struct {
	name   string
	search func(context.Context, time.Time, time.Time, []string) ([]article.Item, error)
}

func (f fakeResearchSearch) Name() string { return f.name }

func (f fakeResearchSearch) SearchAdditional(ctx context.Context, since, until time.Time, terms []string) ([]article.Item, error) {
	return f.search(ctx, since, until, terms)
}

func TestDiscoveryReusesSearchAcrossWindowsAndSuppressesDuplicates(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)
	known := makeItem("Contextual bandits for digital psychiatry", now.AddDate(0, 0, -2))
	discovered := makeItem("Adaptive intervention timing with mobile prompts", now.AddDate(0, 0, -20))
	discovered.SourceName = "arXiv"
	stale := makeItem("Outdated paper", now.AddDate(0, 0, -31))
	source := &fakeSource{items: []article.Item{known}}
	publisher := &fakePublisher{}
	service := &Service{Sources: toSources(source), Store: openStore(t), Publisher: publisher,
		ChannelID: "test", Now: func() time.Time { return now }}
	if _, err := service.Run(ctx, false); err != nil {
		t.Fatal(err)
	}
	plans, searches := 0, 0
	service.DiscoveryEnabled = true
	service.Planner = fakeResearchPlanner(func(_ context.Context, since, until time.Time) ([]string, error) {
		plans++
		if !since.Equal(now.AddDate(0, 0, -30)) || !until.Equal(now) {
			t.Error("unexpected planning window")
		}
		return []string{"adaptive intervention timing"}, nil
	})
	service.Searches = []ResearchSearch{
		fakeResearchSearch{name: "arXiv", search: func(_ context.Context, since, until time.Time, terms []string) ([]article.Item, error) {
			searches++
			if !since.Equal(now.AddDate(0, 0, -30)) || !until.Equal(now) || !slices.Equal(terms, []string{"adaptive intervention timing"}) {
				t.Error("unexpected additional search")
			}
			return []article.Item{known, discovered, stale}, nil
		}},
		fakeResearchSearch{name: "PubMed", search: func(context.Context, time.Time, time.Time, []string) ([]article.Item, error) {
			searches++
			return nil, errors.New("simulated timeout")
		}},
	}
	result, err := service.Run(ctx, true)
	if err != nil || result.ScopeDays != 30 || !result.Partial || result.Selected != 1 || result.Discovered != 2 || plans != 1 || searches != 2 {
		t.Fatalf("scope=%d selected=%d discovered=%d partial=%v plans=%d searches=%d err=%v", result.ScopeDays, result.Selected, result.Discovered, result.Partial, plans, searches, err)
	}
	if result.Items[0].Item.Title != discovered.Title || !strings.Contains(result.Markdown, "**発見経路:** arXiv・追加検索") {
		t.Fatal("discovered paper was not rendered with its discovery route")
	}

	service.Planner = fakeResearchPlanner(func(context.Context, time.Time, time.Time) ([]string, error) {
		return nil, errors.New("invalid JSON")
	})
	source.items = append(source.items, discovered)
	result, err = service.Run(ctx, true)
	if err != nil || !result.Partial || result.Selected != 1 || result.Items[0].Item.AdditionalSearch || searches != 2 {
		t.Fatal("invalid query generation did not fall back to the fixed search")
	}
}
