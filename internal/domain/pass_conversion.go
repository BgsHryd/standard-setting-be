package domain

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type PassCurvePoint struct {
	Score int     `json:"score"`
	Below float64 `json:"below"`
}

// CumulativeBelow converts pass rates at inclusive cut scores to the percentage
// of participants below each score. A sparse table contributes only its own points.
func (c *PassConversion) CumulativeBelow(subject string) []PassCurvePoint {
	points := []PassCurvePoint{}
	if c == nil {
		return points
	}
	for key, pass := range c.Percentages[strings.ToUpper(subject)] {
		score, err := strconv.Atoi(key)
		if err == nil && score >= 0 && pass >= 0 && pass <= 100 {
			points = append(points, PassCurvePoint{Score: score, Below: 100 - pass})
		}
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Score < points[j].Score })
	return points
}

// PassConversion is an uploaded lookup table. Only upload metadata is returned to administrators.
type PassConversion struct {
	Filename     string                        `json:"filename" bson:"filename"`
	RowCount     int                           `json:"rowCount" bson:"rowCount"`
	SubjectCount int                           `json:"subjectCount" bson:"subjectCount"`
	UploadedAt   time.Time                     `json:"uploadedAt" bson:"uploadedAt"`
	Percentages  map[string]map[string]float64 `json:"-" bson:"percentages"`
}

// ProjectedPassPercentage looks up the nearest integer raw points. For weighted
// legacy results, the raw cutoff can be recovered from the frozen test maximum.
func (c *PassConversion) ProjectedPassPercentage(subject string, stats *ItemResult, raw *float64, maximum float64) *float64 {
	percent, _ := c.ProjectedPassResult(subject, stats, raw, maximum)
	return percent
}

func (c *PassConversion) ProjectedPassResult(subject string, stats *ItemResult, raw *float64, maximum float64) (*float64, *int) {
	if c == nil || stats == nil || stats.PanelistCount == 0 {
		return nil, nil
	}
	if raw == nil {
		if NormalizeScoringMethod(stats.ScoringMethod) != ScoringWeighted || maximum <= 0 {
			return nil, nil
		}
		points := stats.Cutoff * maximum / 100
		raw = &points
	}
	if math.IsNaN(*raw) || math.IsInf(*raw, 0) || *raw < 0 || *raw > math.MaxInt32 {
		return nil, nil
	}
	score := int(RoundRawPoints(*raw))
	result, found := c.Percentages[strings.ToUpper(subject)][strconv.Itoa(score)]
	if !found {
		return nil, nil
	}
	return &result, &score
}
