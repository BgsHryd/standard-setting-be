package service

import (
	"testing"

	"standard-setting/backend/internal/domain"
)

func TestRoundItemHistoryContainsOnlyOwnAndPanelAggregate(t *testing.T) {
	own := 0
	other := 52
	snap := domain.RoundSnapshot{
		RoundNumber: 1, PanelistIDs: []string{"own", "other"},
		ItemStatistics: map[string]domain.ItemResult{"item": {Median: 26, PanelistCount: 2}},
		Submissions: []domain.Submission{
			{ItemID: "item", PanelistID: "own", Status: "saved", Answer: domain.Answer{QuestionType: domain.QuestionTypePG, Value: &own}},
			{ItemID: "item", PanelistID: "other", Status: "saved", Answer: domain.Answer{QuestionType: domain.QuestionTypePG, Value: &other}},
		},
	}
	history := map[string][]RoundItemHistory{}
	appendRoundItemHistory(history, snap, "own")
	snap.RoundNumber++
	snap.PanelistIDs = []string{"other"}
	appendRoundItemHistory(history, snap, "own")
	values := history["item"]
	if len(values) != 2 || values[0].RoundNumber != 1 || values[0].OwnValue == nil ||
		*values[0].OwnValue != 0 || values[0].Median == nil || *values[0].Median != 26 ||
		values[1].RoundNumber != 2 || values[1].OwnValue != nil {
		t.Fatalf("wrong prior round history: %+v", values)
	}
}
