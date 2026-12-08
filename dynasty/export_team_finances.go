package dynasty

// TeamFinancesExport is a team's program-points (Dynasty Points) economy as
// stored on the Team row at the moment the save was written. Values are a
// point-in-time snapshot: the save keeps no per-season history, so tracking
// change over time requires exporting one save per season.
//
// Zero is a meaningful value here (e.g. no rollover, nothing spent yet), so
// fields are set whenever present in the save rather than only when positive.
//
// Income categories plus RolloverPoints sum to Budget. Spent categories plus
// Remaining do not always reconcile exactly with Budget (facility discounts,
// renewal reserves and refunds are applied by the game), so no derived
// balance is published.
type TeamFinancesExport struct {
	// Budget is the season's total program points (ProgramPointBudget).
	Budget    *int `json:"budget,omitempty"`
	Remaining *int `json:"remaining,omitempty"`
	// RolloverPoints carried in from the previous season.
	RolloverPoints *int `json:"rolloverPoints,omitempty"`

	// Income by source (program points earned per category).
	BrandExposurePoints      *int `json:"brandExposurePoints,omitempty"`
	ConferencePrestigePoints *int `json:"conferencePrestigePoints,omitempty"`
	ProgramTraditionsPoints  *int `json:"programTraditionsPoints,omitempty"`
	StadiumAtmospherePoints  *int `json:"stadiumAtmospherePoints,omitempty"`
	CoachContractGoalsPoints *int `json:"coachContractGoalsPoints,omitempty"`

	// Spending by category.
	FacilitiesSpent *int `json:"facilitiesSpent,omitempty"`
	StaffSpent      *int `json:"staffSpent,omitempty"`
	RecruitingSpent *int `json:"recruitingSpent,omitempty"`
	NILSpent        *int `json:"nilSpent,omitempty"`

	// Facilities state.
	FacilitiesLevel               *int   `json:"facilitiesLevel,omitempty"` // 0–4
	FacilitiesRenewalCostReserved *int   `json:"facilitiesRenewalCostReserved,omitempty"`
	PendingFacilityUpgrade        string `json:"pendingFacilityUpgrade,omitempty"`
	WasFacilityUpgradedLastYear   *bool  `json:"wasFacilityUpgradedLastYear,omitempty"`
	WasFacilityDowngraded         *bool  `json:"wasFacilityDowngraded,omitempty"`

	// Letter grades shown on the program-points screen.
	BudgetGrade             string `json:"budgetGrade,omitempty"`
	BrandExposureGrade      string `json:"brandExposureGrade,omitempty"`
	ConferencePrestigeGrade string `json:"conferencePrestigeGrade,omitempty"`
	ProgramTraditionsGrade  string `json:"programTraditionsGrade,omitempty"`
	StadiumAtmosphereGrade  string `json:"stadiumAtmosphereGrade,omitempty"`

	// Active team-upgrade (support staff / facility) effects.
	Upgrades *TeamUpgradeEffectsExport `json:"upgrades,omitempty"`
}

// TeamUpgradeEffectsExport mirrors TeamUpgradeProgramStatus: the combined
// effect values of a team's purchased support staff and facility upgrades.
type TeamUpgradeEffectsExport struct {
	ProgramPointIncrease       *int `json:"programPointIncrease,omitempty"`
	FacilitiesBonus            *int `json:"facilitiesBonus,omitempty"`
	FacilitiesDiscount         *int `json:"facilitiesDiscount,omitempty"`
	FacilitiesDecayReduce      *int `json:"facilitiesDecayReduce,omitempty"`
	SupportStaffDiscount       *int `json:"supportStaffDiscount,omitempty"`
	ReduceNILDemands           *int `json:"reduceNilDemands,omitempty"`
	RecruitingHours            *int `json:"recruitingHours,omitempty"`
	OffseasonProgression       *int `json:"offseasonProgression,omitempty"`
	ReducePracticeInjury       *int `json:"reducePracticeInjury,omitempty"`
	IncreasePracticeWTRecovery *int `json:"increasePracticeWtRecovery,omitempty"`
	SeasonHealthImpact         *int `json:"seasonHealthImpact,omitempty"`
}

func setOptionalBool(record Record, name string, dst **bool) {
	v, ok := record.Get(name)
	if !ok {
		return
	}
	b := v.Bool
	*dst = &b
}

// optionalGrade returns a normalized letter grade, dropping the schema
// default "Incomplete" placeholder.
func optionalGrade(record Record, name string) string {
	g := normalizeEnum(stringField(record, name))
	if g == "Incomplete" {
		return ""
	}
	return g
}

func (f *File) teamFinancesFromRecord(record Record) *TeamFinancesExport {
	out := &TeamFinancesExport{}
	setOptionalInt(record, "ProgramPointBudget", &out.Budget)
	setOptionalInt(record, "RemainingProgramPoints", &out.Remaining)
	setOptionalInt(record, "RolloverProgramPoints", &out.RolloverPoints)

	setOptionalInt(record, "BrandExposureProgramPoints", &out.BrandExposurePoints)
	setOptionalInt(record, "ConferencePrestigeProgramPoints", &out.ConferencePrestigePoints)
	setOptionalInt(record, "ProgramTraditionsProgramPoints", &out.ProgramTraditionsPoints)
	setOptionalInt(record, "StadiumAtmosphereProgramPoints", &out.StadiumAtmospherePoints)
	setOptionalInt(record, "CoachContractGoalsProgramPoints", &out.CoachContractGoalsPoints)

	setOptionalInt(record, "FacilitiesProgramPointsSpent", &out.FacilitiesSpent)
	setOptionalInt(record, "StaffProgramPointsSpent", &out.StaffSpent)
	setOptionalInt(record, "RecruitProgramPointsSpent", &out.RecruitingSpent)
	setOptionalInt(record, "NILProgramPointsSpent", &out.NILSpent)

	setOptionalInt(record, "FacilitiesLevel", &out.FacilitiesLevel)
	setOptionalInt(record, "FacilitiesRenewalCostReserved", &out.FacilitiesRenewalCostReserved)
	if p := normalizeEnum(stringField(record, "PendingFacilityUpgrade")); p != "None" {
		out.PendingFacilityUpgrade = p
	}
	setOptionalBool(record, "WasFacilityUpgradedLastYear", &out.WasFacilityUpgradedLastYear)
	setOptionalBool(record, "WasFacilityDowngraded", &out.WasFacilityDowngraded)

	out.BudgetGrade = optionalGrade(record, "ProgramPointsBudgetGrade")
	out.BrandExposureGrade = optionalGrade(record, "ProgramPointsBrandExposureGrade")
	out.ConferencePrestigeGrade = optionalGrade(record, "ProgramPointsConferencePrestigeGrade")
	out.ProgramTraditionsGrade = optionalGrade(record, "ProgramPointsProgramTraditionsGrade")
	out.StadiumAtmosphereGrade = optionalGrade(record, "ProgramPointsStadiumAtmosphereGrade")

	out.Upgrades = f.teamUpgradeEffects(record)

	if out.Budget == nil && out.Remaining == nil && out.FacilitiesLevel == nil {
		return nil
	}
	return out
}

func (f *File) teamUpgradeEffects(record Record) *TeamUpgradeEffectsExport {
	ref, ok := record.Get("TeamUpgradeProgramStatus")
	if !ok || ref.Reference == nil {
		return nil
	}
	status, ok := f.RecordByReference("TeamUpgradeProgramStatus", ref.Reference)
	if !ok {
		return nil
	}
	out := &TeamUpgradeEffectsExport{}
	setOptionalInt(status, "ProgramPointIncrease", &out.ProgramPointIncrease)
	setOptionalInt(status, "FacilitiesBonus", &out.FacilitiesBonus)
	setOptionalInt(status, "FacilitiesDiscount", &out.FacilitiesDiscount)
	setOptionalInt(status, "FacilitiesDecayReduce", &out.FacilitiesDecayReduce)
	setOptionalInt(status, "SupportStaffDiscount", &out.SupportStaffDiscount)
	setOptionalInt(status, "ReduceNILDemands", &out.ReduceNILDemands)
	setOptionalInt(status, "RecruitingHours", &out.RecruitingHours)
	setOptionalInt(status, "OffseasonProgression", &out.OffseasonProgression)
	setOptionalInt(status, "ReducePracticeInjury", &out.ReducePracticeInjury)
	setOptionalInt(status, "IncreasePracticeWTRecovery", &out.IncreasePracticeWTRecovery)
	setOptionalInt(status, "SeasonHealthImpact", &out.SeasonHealthImpact)
	return out
}
