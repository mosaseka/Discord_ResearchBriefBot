package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mosaseka/Discord_ResearchBriefBot/internal/article"
)

type ResearchPlanner interface {
	ResearchTerms(context.Context, time.Time, time.Time) ([]string, error)
}

type ResearchSearch interface {
	Name() string
	SearchAdditional(context.Context, time.Time, time.Time, []string) ([]article.Item, error)
}

func (s *Service) discover(ctx context.Context, now time.Time, runID string) ([]article.Item, error) {
	if s.Planner == nil || len(s.Searches) == 0 {
		return nil, errors.New("Gemini research discovery credentials or clients missing")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	since := now.AddDate(0, 0, -30)
	terms, err := s.Planner.ResearchTerms(ctx, since, now)
	if err != nil {
		return nil, errors.New("Gemini research query generation failed")
	}
	var out []article.Item
	var joined error
	for _, search := range s.Searches {
		items, fetchErr := search.SearchAdditional(ctx, since, now, terms)
		for _, item := range items[:min(20, len(items))] {
			if !item.PublishedAt.IsZero() && !item.PublishedAt.Before(since) && !item.PublishedAt.After(now) {
				item.AdditionalSearch = true
				out = append(out, item)
			}
		}
		if fetchErr != nil {
			fetchErr = fmt.Errorf("%s additional search failed", search.Name())
		}
		auditErr := s.Store.RecordSourceFetch(context.WithoutCancel(ctx), runID, search.Name()+" (additional search)", 30, len(items), fetchErr)
		joined = errors.Join(joined, fetchErr, auditErr)
		if ctx.Err() != nil {
			break
		}
	}
	return out, joined
}
