package riskcalc

import "testing"

func ptr(n int) *int { return &n }

func TestOwnerFixtures(t *testing.T) {
	for _, tc := range []struct {
		in     Inputs
		status string
		cents  int
		class  string
	}{
		{Inputs{ptr(85), ptr(5), "INTERNET", "CONFIRMED", "ACTIVE"}, "COMPLETE", 940, "CRITICAL"},
		{Inputs{ptr(50), ptr(3), "INTERNAL", "NOT_OBSERVED", "NOT_OBSERVED"}, "COMPLETE", 425, "MEDIUM"},
		{Inputs{ptr(50), nil, "INTERNAL", "NOT_OBSERVED", "NOT_OBSERVED"}, "INSUFFICIENT_DATA", 0, ""},
	} {
		r := Calculate(tc.in)
		if r.Status != tc.status || r.Class != tc.class || (r.ScoreCents != nil && *r.ScoreCents != tc.cents) || (tc.status == "INSUFFICIENT_DATA" && r.ScoreCents != nil) {
			t.Fatalf("%+v: %+v", tc.in, r)
		}
	}
}

func TestBoundariesAndHalfUp(t *testing.T) {
	for _, tc := range []struct {
		cvss, criticality         int
		exposure, exploit, threat string
		cents                     int
		class                     string
	}{
		{0, 1, "ISOLATED", "NOT_OBSERVED", "NOT_OBSERVED", 80, "LOW"},
		{100, 5, "INTERNET", "CONFIRMED", "ACTIVE", 1000, "CRITICAL"},
		{50, 3, "INTERNAL", "NOT_OBSERVED", "NOT_OBSERVED", 425, "MEDIUM"},
	} {
		r := Calculate(Inputs{ptr(tc.cvss), ptr(tc.criticality), tc.exposure, tc.exploit, tc.threat})
		if *r.ScoreCents != tc.cents || r.Class != tc.class {
			t.Fatalf("got %+v", r)
		}
	}
}

func TestCVSSVersions(t *testing.T) {
	vectors := []struct {
		version, vector string
		score           float64
	}{
		{"3.0", "CVSS:3.0/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", 9.8},
		{"3.1", "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", 9.8},
		{"4.0", "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:H/SI:H/SA:H", 10.0},
	}
	for _, tc := range vectors {
		got, verified, err := ValidateCVSS(tc.version, tc.vector, &tc.score)
		if err != nil || !verified || got != tc.score {
			t.Fatalf("%s: %v %v %v", tc.version, got, verified, err)
		}
	}
	wrong := 5.0
	if _, _, err := ValidateCVSS("3.1", vectors[1].vector, &wrong); err == nil {
		t.Fatal("inconsistent score accepted")
	}
	if _, _, err := ValidateCVSS("4.0", vectors[2].vector+"/E:U", nil); err == nil {
		t.Fatal("non-base vector accepted")
	}
	if _, _, err := ValidateCVSS("3.1", "CVSS:3.1/AV:N", nil); err == nil {
		t.Fatal("incomplete vector accepted")
	}
	if _, _, err := ValidateCVSS("4.0", "", nil); err == nil {
		t.Fatal("missing score accepted")
	}
}

func TestClassificationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		cents int
		class string
	}{{0, "LOW"}, {399, "LOW"}, {400, "MEDIUM"}, {699, "MEDIUM"}, {700, "HIGH"}, {899, "HIGH"}, {900, "CRITICAL"}, {1000, "CRITICAL"}, {1001, ""}} {
		if got := Classify(tc.cents); got != tc.class {
			t.Fatalf("%d: %s", tc.cents, got)
		}
	}
	if roundHalfUp(1004, 10) != 100 || roundHalfUp(1005, 10) != 101 {
		t.Fatal("round-half-up failed")
	}
}
