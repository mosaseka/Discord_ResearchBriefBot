package summarizer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var researchPhrase = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 -]{1,59}$`)

func (g *Gemini) ResearchTerms(ctx context.Context, since, until time.Time) ([]string, error) {
	const instruction = `メンタルヘルスの研究をPubMedとarXivで追加検索するため、英語の検索語句を1〜4件作ってください。JITAI、強化学習、介入タイミング、タスクスケジューリングなどに接点のある研究手法や介入の用語を選んでください。メンタルヘルスの条件と日付はプログラムが追加するので、語句だけを返してください。URL、論文タイトル、検索演算子は返さないでください。`
	const schema = `{"type":"object","properties":{"terms":{"type":"array","items":{"type":"string"},"minItems":1,"maxItems":4}},"required":["terms"],"additionalProperties":false}`
	body, err := g.generateJSON(ctx, instruction, fmt.Sprintf("Publication window: %s to %s", since.Format(time.DateOnly), until.Format(time.DateOnly)), schema)
	if err != nil {
		return nil, err
	}
	var result map[string][]string
	if json.Unmarshal(body, &result) != nil || len(result) != 1 || len(result["terms"]) > 4 {
		return nil, errors.New("invalid Gemini research terms")
	}
	var terms []string
	seen := make(map[string]bool)
	for _, raw := range result["terms"] {
		term := strings.Join(strings.Fields(raw), " ")
		if !researchPhrase.MatchString(term) {
			return nil, errors.New("invalid Gemini research phrase")
		}
		key := strings.ToLower(term)
		if !seen[key] {
			seen[key] = true
			terms = append(terms, term)
		}
	}
	if len(terms) == 0 {
		return nil, errors.New("empty Gemini research terms")
	}
	return terms, nil
}
