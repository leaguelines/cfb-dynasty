package exporter

import (
	"testing"

	"github.com/leaguelines/cfb-dynasty/dynasty"
)

func TestTeamFinancesRowsMatchHeader(t *testing.T) {
	ip := func(v int) *int { return &v }
	bp := func(v bool) *bool { return &v }
	exp := dynasty.Export{Teams: []dynasty.TeamExport{
		{ID: 1, LongName: "No Finances", TeamPrestige: ip(0)},
		{ID: 2, LongName: "No Upgrades", TeamPrestige: ip(3), Finances: &dynasty.TeamFinancesExport{Budget: ip(500)}},
		{ID: 3, LongName: "Full", TeamPrestige: ip(9), PrestigeRank: ip(4), Finances: &dynasty.TeamFinancesExport{
			Budget: ip(13360), Remaining: ip(4620), RolloverPoints: ip(0), NILSpent: ip(3755),
			WasFacilityDowngraded: bp(false), BudgetGrade: "Aplus",
			Upgrades: &dynasty.TeamUpgradeEffectsExport{SeasonHealthImpact: ip(7)},
		}},
	}}
	header := teamFinancesCollection.Header
	rows := teamFinancesCollection.Rows(exp)
	if len(rows) != 3 {
		t.Fatalf("rows = %d want 3", len(rows))
	}
	for i, r := range rows {
		if len(r) != len(header) {
			t.Fatalf("row %d has %d cols, header has %d", i, len(r), len(header))
		}
	}
	col := func(name string) int {
		for i, h := range header {
			if h == name {
				return i
			}
		}
		t.Fatalf("missing column %q", name)
		return -1
	}
	if got := rows[0][col("prestigeStars")]; got != "0" {
		t.Errorf("zero prestige stars = %q want \"0\"", got)
	}
	full := rows[2]
	checks := map[string]string{
		"prestigeStars": "4.5", "budget": "13360", "rolloverPoints": "0", "nilSpent": "3755",
		"wasFacilityDowngraded": "false", "budgetGrade": "Aplus", "upgradeSeasonHealthImpact": "7",
	}
	for name, want := range checks {
		if got := full[col(name)]; got != want {
			t.Errorf("%s = %q want %q", name, got, want)
		}
	}
}
