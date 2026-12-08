package dynasty

import "testing"

func TestTeamFinancesIncomeSumsToBudget(t *testing.T) {
	skipIfShortIntegration(t)
	file := openSeasonSave(t)
	exports, err := file.buildTeamExports()
	if err != nil {
		t.Fatal(err)
	}

	val := func(p *int) int {
		if p == nil {
			return 0
		}
		return *p
	}

	withFinances := 0
	for _, team := range exports {
		fin := team.Finances
		if fin == nil || fin.Budget == nil {
			continue
		}
		withFinances++
		income := val(fin.BrandExposurePoints) + val(fin.ConferencePrestigePoints) +
			val(fin.ProgramTraditionsPoints) + val(fin.StadiumAtmospherePoints) +
			val(fin.CoachContractGoalsPoints) + val(fin.RolloverPoints)
		if income != *fin.Budget {
			t.Errorf("%s: income+rollover = %d, budget = %d", team.LongName, income, *fin.Budget)
		}
		if fin.FacilitiesLevel != nil && (*fin.FacilitiesLevel < 0 || *fin.FacilitiesLevel > 4) {
			t.Errorf("%s: facilitiesLevel = %d out of range", team.LongName, *fin.FacilitiesLevel)
		}
	}
	if withFinances < 100 {
		t.Fatalf("teams with finances = %d, want at least 100", withFinances)
	}
}
