package exporter

import "github.com/leaguelines/cfb-dynasty/dynasty"

// teamFinancesCollection flattens each team's program-points economy
// (dynasty.TeamFinancesExport) into one row per team. Values are a snapshot of
// the save at export time; export one save per season to build a history.
var teamFinancesCollection = Collection{
	Name:  "teamFinances",
	Title: "Team Finances",
	Count: func(e dynasty.Export) int { return len(e.Teams) },
	JSON: func(e dynasty.Export) any {
		type row struct {
			TeamID       int                         `json:"teamId"`
			TeamName     string                      `json:"teamName"`
			Conference   string                      `json:"conference,omitempty"`
			TeamPrestige *int                        `json:"teamPrestige,omitempty"`
			PrestigeRank *int                        `json:"prestigeRank,omitempty"`
			Finances     *dynasty.TeamFinancesExport `json:"finances,omitempty"`
		}
		out := make([]row, 0, len(e.Teams))
		for _, t := range e.Teams {
			out = append(out, row{t.ID, t.LongName, t.Conference, t.TeamPrestige, t.PrestigeRank, t.Finances})
		}
		return out
	},
	Header: []string{
		"teamId", "teamName", "conference", "teamPrestige", "prestigeStars", "prestigeRank",
		"budget", "remaining", "rolloverPoints",
		"brandExposurePoints", "conferencePrestigePoints", "programTraditionsPoints", "stadiumAtmospherePoints", "coachContractGoalsPoints",
		"facilitiesSpent", "staffSpent", "recruitingSpent", "nilSpent",
		"facilitiesLevel", "facilitiesRenewalCostReserved", "pendingFacilityUpgrade", "wasFacilityUpgradedLastYear", "wasFacilityDowngraded",
		"budgetGrade", "brandExposureGrade", "conferencePrestigeGrade", "programTraditionsGrade", "stadiumAtmosphereGrade",
		"upgradeProgramPointIncrease", "upgradeFacilitiesBonus", "upgradeFacilitiesDiscount", "upgradeFacilitiesDecayReduce",
		"upgradeSupportStaffDiscount", "upgradeReduceNilDemands", "upgradeRecruitingHours", "upgradeOffseasonProgression",
		"upgradeReducePracticeInjury", "upgradeIncreasePracticeWtRecovery", "upgradeSeasonHealthImpact",
	},
	Rows: func(e dynasty.Export) [][]string {
		rows := make([][]string, 0, len(e.Teams))
		for _, t := range e.Teams {
			row := []string{
				fmtInt(t.ID), t.LongName, t.Conference,
				fmtIntPtr(t.TeamPrestige), financesPrestigeStars(t), fmtIntPtr(t.PrestigeRank),
			}
			f := t.Finances
			if f == nil {
				rows = append(rows, append(row, blanks(33)...))
				continue
			}
			row = append(row,
				fmtIntPtr(f.Budget), fmtIntPtr(f.Remaining), fmtIntPtr(f.RolloverPoints),
				fmtIntPtr(f.BrandExposurePoints), fmtIntPtr(f.ConferencePrestigePoints), fmtIntPtr(f.ProgramTraditionsPoints),
				fmtIntPtr(f.StadiumAtmospherePoints), fmtIntPtr(f.CoachContractGoalsPoints),
				fmtIntPtr(f.FacilitiesSpent), fmtIntPtr(f.StaffSpent), fmtIntPtr(f.RecruitingSpent), fmtIntPtr(f.NILSpent),
				fmtIntPtr(f.FacilitiesLevel), fmtIntPtr(f.FacilitiesRenewalCostReserved), f.PendingFacilityUpgrade,
				fmtBoolPtr(f.WasFacilityUpgradedLastYear), fmtBoolPtr(f.WasFacilityDowngraded),
				f.BudgetGrade, f.BrandExposureGrade, f.ConferencePrestigeGrade, f.ProgramTraditionsGrade, f.StadiumAtmosphereGrade,
			)
			u := f.Upgrades
			if u == nil {
				u = &dynasty.TeamUpgradeEffectsExport{}
			}
			row = append(row,
				fmtIntPtr(u.ProgramPointIncrease), fmtIntPtr(u.FacilitiesBonus), fmtIntPtr(u.FacilitiesDiscount), fmtIntPtr(u.FacilitiesDecayReduce),
				fmtIntPtr(u.SupportStaffDiscount), fmtIntPtr(u.ReduceNILDemands), fmtIntPtr(u.RecruitingHours), fmtIntPtr(u.OffseasonProgression),
				fmtIntPtr(u.ReducePracticeInjury), fmtIntPtr(u.IncreasePracticeWTRecovery), fmtIntPtr(u.SeasonHealthImpact),
			)
			rows = append(rows, row)
		}
		return rows
	},
}

func fmtBoolPtr(v *bool) string {
	if v == nil {
		return ""
	}
	return fmtBool(*v)
}

// financesPrestigeStars renders TeamPrestige half-star units as a star count,
// keeping the real 0★ tier that prestigeStarsLabel leaves blank.
func financesPrestigeStars(t dynasty.TeamExport) string {
	if t.TeamPrestige == nil {
		return ""
	}
	if *t.TeamPrestige == 0 {
		return "0"
	}
	return prestigeStarsLabel(*t.TeamPrestige)
}
