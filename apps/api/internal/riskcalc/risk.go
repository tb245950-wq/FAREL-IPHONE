package riskcalc

import (
	"errors"
	"math"
	"strings"
	"time"

	cvss30 "github.com/pandatix/go-cvss/30"
	cvss31 "github.com/pandatix/go-cvss/31"
	cvss40 "github.com/pandatix/go-cvss/40"
)

const Methodology = "CONTEXTUAL_RISK_WEIGHTED_V1"

// ValidateCVSS accepts only complete base vectors; supplemental metrics cannot alter a base score.
func ValidateCVSS(version, vector string, supplied *float64) (float64, bool, error) {
	if version != "3.0" && version != "3.1" && version != "4.0" {
		return 0, false, errors.New("unsupported CVSS version")
	}
	if supplied != nil && (math.IsNaN(*supplied) || math.IsInf(*supplied, 0) || *supplied < 0 || *supplied > 10 || math.Abs(*supplied*10-math.Round(*supplied*10)) > 1e-8) {
		return 0, false, errors.New("invalid CVSS score")
	}
	if vector == "" {
		if supplied == nil {
			return 0, false, errors.New("CVSS score required")
		}
		return *supplied, false, nil
	}
	base := []string{"AV", "AC", "PR", "UI", "S", "C", "I", "A"}
	if version == "4.0" {
		base = []string{"AV", "AC", "AT", "PR", "UI", "VC", "VI", "VA", "SC", "SI", "SA"}
	}
	parts := strings.Split(vector, "/")
	if len(parts) != len(base)+1 || parts[0] != "CVSS:"+version {
		return 0, false, errors.New("complete base vector required")
	}
	seen := map[string]bool{}
	for _, part := range parts[1:] {
		pair := strings.Split(part, ":")
		if len(pair) != 2 || pair[1] == "" || seen[pair[0]] {
			return 0, false, errors.New("invalid CVSS vector")
		}
		seen[pair[0]] = true
	}
	for _, key := range base {
		if !seen[key] {
			return 0, false, errors.New("missing CVSS base metric")
		}
	}
	var score float64
	var err error
	switch version {
	case "3.0":
		var v *cvss30.CVSS30
		v, err = cvss30.ParseVector(vector)
		if err == nil {
			score = v.BaseScore()
		}
	case "3.1":
		var v *cvss31.CVSS31
		v, err = cvss31.ParseVector(vector)
		if err == nil {
			score = v.BaseScore()
		}
	case "4.0":
		var v *cvss40.CVSS40
		v, err = cvss40.ParseVector(vector)
		if err == nil {
			score = v.Score()
		}
	}
	if err != nil || (supplied != nil && math.Abs(score-*supplied) > 1e-8) {
		return 0, false, errors.New("CVSS vector and score disagree")
	}
	return score, true, nil
}

type Inputs struct {
	CVSS                             *int // score in tenths, 0–100
	Criticality                      *int
	Exposure, Exploitability, Threat string
}

type Result struct {
	Status        string
	ScoreCents    *int
	Class         string
	Missing       []string
	Normalized    map[string]int // tenths
	Weights       map[string]int // percentage points
	Contributions map[string]int // cents, half-up per factor
}

func Calculate(in Inputs) Result {
	r := Result{Status: "INSUFFICIENT_DATA", Normalized: map[string]int{}, Weights: map[string]int{"CVSS": 40, "CRITICALITY": 25, "EXPOSURE": 15, "EXPLOITABILITY": 10, "THREAT": 10}, Contributions: map[string]int{}}
	if in.CVSS == nil || *in.CVSS < 0 || *in.CVSS > 100 {
		r.Missing = append(r.Missing, "CVSS")
	} else {
		r.Normalized["CVSS"] = *in.CVSS
	}
	if in.Criticality == nil || *in.Criticality < 1 || *in.Criticality > 5 {
		r.Missing = append(r.Missing, "CRITICALITY")
	} else {
		r.Normalized["CRITICALITY"] = *in.Criticality * 20
	}
	switch in.Exposure {
	case "INTERNET":
		r.Normalized["EXPOSURE"] = 100
	case "INTERNAL":
		r.Normalized["EXPOSURE"] = 50
	case "ISOLATED":
		r.Normalized["EXPOSURE"] = 20
	default:
		r.Missing = append(r.Missing, "EXPOSURE")
	}
	switch in.Exploitability {
	case "CONFIRMED":
		r.Normalized["EXPLOITABILITY"] = 100
	case "NOT_OBSERVED":
		r.Normalized["EXPLOITABILITY"] = 0
	default:
		r.Missing = append(r.Missing, "EXPLOITABILITY")
	}
	switch in.Threat {
	case "ACTIVE":
		r.Normalized["THREAT"] = 100
	case "NOT_OBSERVED":
		r.Normalized["THREAT"] = 0
	default:
		r.Missing = append(r.Missing, "THREAT")
	}
	if len(r.Missing) > 0 {
		return r
	}
	sum := 0
	for key, value := range r.Normalized {
		weighted := value * r.Weights[key]
		r.Contributions[key] = roundHalfUp(weighted, 10)
		sum += weighted
	}
	cents := roundHalfUp(sum, 10)
	r.ScoreCents = &cents
	r.Status = "COMPLETE"
	r.Class = Classify(cents)
	return r
}

func roundHalfUp(numerator, denominator int) int { return (numerator + denominator/2) / denominator }

func Classify(cents int) string {
	switch {
	case cents < 0 || cents > 1000:
		return ""
	case cents < 400:
		return "LOW"
	case cents < 700:
		return "MEDIUM"
	case cents < 900:
		return "HIGH"
	default:
		return "CRITICAL"
	}
}

func Fresh(verified, now time.Time, days int) bool {
	return !verified.After(now) && !verified.Before(now.Add(-time.Duration(days)*24*time.Hour))
}
