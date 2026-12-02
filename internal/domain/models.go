package domain

import "time"

type Role string

const (
	RoleAdminSuper     Role = "admin_super"
	RoleAdmin          Role = "admin"
	RoleUserMonitoring Role = "user_monitoring"
	RolePICMapel       Role = "pic_mapel"
	RolePanelist       Role = "panelis"
)

func (role Role) IsAdministrative() bool {
	return role == RoleAdminSuper || role == RoleAdmin
}

type ProjectStatus string

const (
	ProjectDraft     ProjectStatus = "draft"
	ProjectActive    ProjectStatus = "active"
	ProjectCompleted ProjectStatus = "completed"
)

type ItemUsageStatus string

const (
	ItemAvailable ItemUsageStatus = "available"
	ItemAllocated ItemUsageStatus = "allocated"
	ItemTested    ItemUsageStatus = "tested"
)

type QuestionType string

const (
	QuestionTypePG          QuestionType = "pilihan_ganda"
	QuestionTypeComplex     QuestionType = "pilihan_ganda_kompleks"
	QuestionTypeComplexMCMA QuestionType = "pilihan_ganda_kompleks_mcma"
	QuestionTypeComplexBS   QuestionType = "pilihan_ganda_kompleks_bs"
	QuestionTypeEssay       QuestionType = "essay"
)

// UsesDistribution keeps complex subtypes and legacy items on the same scoring path.
func (kind QuestionType) UsesDistribution() bool {
	switch kind {
	case QuestionTypeComplex, QuestionTypeComplexMCMA, QuestionTypeComplexBS, QuestionTypeEssay:
		return true
	default:
		return false
	}
}

type User struct {
	SlotID             string     `json:"slotId,omitempty" bson:"slotId,omitempty"`
	Removed            bool       `json:"removed" bson:"removed"`
	AuthVersion        int        `json:"-" bson:"authVersion"`
	ID                 string     `json:"id" bson:"_id,omitempty"`
	Username           string     `json:"username" bson:"username"`
	Name               string     `json:"name" bson:"name"`
	PasswordHash       string     `json:"-" bson:"passwordHash"`
	Role               Role       `json:"role" bson:"role"`
	ProjectID          string     `json:"projectId,omitempty" bson:"projectId,omitempty"`
	ProjectName        string     `json:"projectName,omitempty" bson:"projectName,omitempty"`
	SubjectCode        string     `json:"subjectCode,omitempty" bson:"subjectCode,omitempty"`
	MustChangePassword bool       `json:"mustChangePassword" bson:"mustChangePassword"`
	Active             bool       `json:"active" bson:"active"`
	LastLoginAt        *time.Time `json:"lastLoginAt,omitempty" bson:"lastLoginAt,omitempty"`
	CreatedAt          time.Time  `json:"createdAt" bson:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt" bson:"updatedAt"`
}

type Project struct {
	PassConversion        *PassConversion  `json:"-" bson:"passConversion,omitempty"`
	WorkflowVersion       int              `json:"workflowVersion" bson:"workflowVersion"`
	PlannedRounds         int              `json:"plannedRounds" bson:"plannedRounds"`
	SimulationEnabled     bool             `json:"simulationEnabled" bson:"simulationEnabled"`
	FeatureVersion        int              `json:"featureVersion" bson:"featureVersion"`
	CollectContactPanelis bool             `json:"collectContactPanelis" bson:"collectContactPanelis"`
	RoundingPolicy        string           `json:"roundingPolicy" bson:"roundingPolicy"`
	ScoringMethod         string           `json:"scoringMethod" bson:"scoringMethod,omitempty"`
	SourceProjectID       string           `json:"sourceProjectId,omitempty" bson:"sourceProjectId,omitempty"`
	EvaluationClosed      bool             `json:"evaluationClosed" bson:"evaluationClosed"`
	Version               int              `json:"version" bson:"version"`
	ItemsEditable         bool             `json:"itemsEditable" bson:"-"`
	ID                    string           `json:"id" bson:"_id,omitempty"`
	Code                  string           `json:"code" bson:"code"`
	Name                  string           `json:"name" bson:"name"`
	Description           string           `json:"description,omitempty" bson:"description,omitempty"`
	StartDate             time.Time        `json:"startDate" bson:"startDate"`
	EndDate               time.Time        `json:"endDate" bson:"endDate"`
	Status                ProjectStatus    `json:"status" bson:"status"`
	WizardStep            int              `json:"wizardStep" bson:"wizardStep"`
	Subjects              []ProjectSubject `json:"subjects" bson:"subjects"`
	AccountsGenerated     bool             `json:"accountsGenerated" bson:"accountsGenerated"`
	CreatedBy             string           `json:"createdBy" bson:"createdBy"`
	CompletedAt           *time.Time       `json:"completedAt,omitempty" bson:"completedAt,omitempty"`
	CreatedAt             time.Time        `json:"createdAt" bson:"createdAt"`
	UpdatedAt             time.Time        `json:"updatedAt" bson:"updatedAt"`
}

type CandidateDefinitionRevision struct {
	Version    int       `json:"version" bson:"version"`
	Definition string    `json:"definition" bson:"definition"`
	ActorID    string    `json:"actorId,omitempty" bson:"actorId,omitempty"`
	CreatedAt  time.Time `json:"createdAt" bson:"createdAt"`
}

type ProjectSubject struct {
	SEM                 *float64                      `json:"sem" bson:"sem"`
	ShowKJ              bool                          `json:"showKJ" bson:"showKJ"`
	ShowMeasure         bool                          `json:"showMeasure" bson:"showMeasure"`
	ShowPValue          *bool                         `json:"showPValue,omitempty" bson:"showPValue,omitempty"`
	ShowWrightMap       *bool                         `json:"showWrightMap,omitempty" bson:"showWrightMap,omitempty"`
	PracticeStatus      string                        `json:"practiceStatus" bson:"practiceStatus"`
	FinalNBK            *NBKDecision                  `json:"finalNBK,omitempty" bson:"finalNBK,omitempty"`
	CandidateHistory    []CandidateDefinitionRevision `json:"candidateHistory,omitempty" bson:"candidateHistory,omitempty"`
	CandidateDefinition string                        `json:"candidateDefinition" bson:"candidateDefinition"`
	CandidateVersion    int                           `json:"candidateVersion" bson:"candidateVersion"`
	Slots               []PersonnelSlot               `json:"slots" bson:"slots"`
	Code                string                        `json:"code" bson:"code"`
	Name                string                        `json:"name" bson:"name"`
	ItemIDs             []string                      `json:"itemIds" bson:"itemIds"`
	PICUserID           string                        `json:"picUserId,omitempty" bson:"picUserId,omitempty"`
	PICName             string                        `json:"picName,omitempty" bson:"picName,omitempty"`
	PanelistCount       int                           `json:"panelistCount" bson:"panelistCount"`
	PanelistUserIDs     []string                      `json:"panelistUserIds,omitempty" bson:"panelistUserIds,omitempty"`
	PanelistNames       []string                      `json:"panelistNames,omitempty" bson:"panelistNames,omitempty"`
}

func (s ProjectSubject) WrightMapVisibleToPanelists() bool {
	return s.ShowWrightMap != nil && *s.ShowWrightMap
}

func (s ProjectSubject) PValueVisibleToPanelists() bool {
	if s.ShowPValue == nil {
		// Before the separate switch, P-Value followed Measure.
		return s.ShowMeasure
	}
	return *s.ShowPValue
}

// KJ, Measure, and P-Value are exposed only through DTOs with an explicit access policy.
type Item struct {
	ProjectHistory  []ItemProjectUsage `json:"projectHistory" bson:"projectHistory"`
	ID              string             `json:"id" bson:"_id"`
	SubjectCode     string             `json:"subjectCode" bson:"subjectCode"`
	SubjectName     string             `json:"subjectName" bson:"subjectName"`
	QuestionType    QuestionType       `json:"questionType" bson:"questionType"`
	MaxScore        int                `json:"maxScore" bson:"maxScore"`
	OptionCount     *int               `json:"optionCount,omitempty" bson:"optionCount,omitempty"`
	KJ              string             `json:"-" bson:"kj,omitempty"`
	Measure         *float64           `json:"-" bson:"measure,omitempty"`
	MeasureCategory string             `json:"-" bson:"measureCategory,omitempty"`
	PValue          *float64           `json:"-" bson:"pValue,omitempty"`
	Rubric          []string           `json:"rubric,omitempty" bson:"rubric,omitempty"`
	UsageStatus     ItemUsageStatus    `json:"usageStatus" bson:"usageStatus"`
	ProjectID       string             `json:"projectId,omitempty" bson:"projectId,omitempty"`
	ProjectName     string             `json:"projectName,omitempty" bson:"projectName,omitempty"`
	ReadOnly        bool               `json:"readOnly" bson:"readOnly"`
	FinalResult     *ItemResult        `json:"finalResult,omitempty" bson:"finalResult,omitempty"`
	CreatedAt       time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type ItemResult struct {
	ProjectionScore             *int      `json:"projectionScore,omitempty" bson:"-"`
	SubjectCode                 string    `json:"subjectCode,omitempty" bson:"subjectCode,omitempty"`
	ProjectionPercent           *float64  `json:"projectionPercent,omitempty" bson:"-"`
	ScoringMethod               string    `json:"scoringMethod,omitempty" bson:"scoringMethod,omitempty"`
	StandardDeviationMethod     string    `json:"standardDeviationMethod" bson:"standardDeviationMethod,omitempty"`
	PopulationStandardDeviation *float64  `json:"populationStandardDeviation" bson:"populationStandardDeviation,omitempty"`
	Revision                    int       `json:"revision" bson:"revision"`
	SampleStandardDeviation     *float64  `json:"sampleStandardDeviation" bson:"sampleStandardDeviation"`
	StandardError               *float64  `json:"standardError" bson:"standardError"`
	OperationalCutoff           float64   `json:"operationalCutoff" bson:"operationalCutoff"`
	RoundingPolicy              string    `json:"roundingPolicy" bson:"roundingPolicy"`
	PanelistIDs                 []string  `json:"panelistIds,omitempty" bson:"panelistIds,omitempty"`
	RoundNumber                 int       `json:"roundNumber" bson:"roundNumber"`
	Cutoff                      float64   `json:"cutoff" bson:"cutoff"`
	Mean                        float64   `json:"mean" bson:"mean"`
	Median                      float64   `json:"median" bson:"median"`
	StandardDev                 float64   `json:"standardDeviation" bson:"standardDeviation"`
	Minimum                     float64   `json:"minimum" bson:"minimum"`
	Maximum                     float64   `json:"maximum" bson:"maximum"`
	PanelistCount               int       `json:"panelistCount" bson:"panelistCount"`
	CompletedAt                 time.Time `json:"completedAt" bson:"completedAt"`
}

type Round struct {
	Starts            []RoundStart     `json:"-" bson:"starts"`
	Receipts          []RoundReceipt   `json:"-" bson:"receipts"`
	Revision          int              `json:"revision" bson:"revision"`
	ExcludedPanelists []RoundExclusion `json:"excludedPanelists" bson:"excludedPanelists"`
	FinalSnapshot     *RoundSnapshot   `json:"finalSnapshot,omitempty" bson:"finalSnapshot,omitempty"`
	Snapshots         []RoundSnapshot  `json:"snapshots,omitempty" bson:"snapshots,omitempty"`
	ID                string           `json:"id" bson:"_id,omitempty"`
	ProjectID         string           `json:"projectId" bson:"projectId"`
	SubjectCode       string           `json:"subjectCode" bson:"subjectCode"`
	Number            int              `json:"number" bson:"number"`
	Status            string           `json:"status" bson:"status"`
	EndsAt            *time.Time       `json:"endsAt,omitempty" bson:"endsAt,omitempty"`
	FinalizedAt       *time.Time       `json:"finalizedAt,omitempty" bson:"finalizedAt,omitempty"`
	FinalizedBy       string           `json:"finalizedBy,omitempty" bson:"finalizedBy,omitempty"`
	CreatedAt         time.Time        `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time        `json:"updatedAt" bson:"updatedAt"`
}

type Answer struct {
	MaxScore     int          `json:"maxScore,omitempty" bson:"maxScore,omitempty"`
	QuestionType QuestionType `json:"questionType" bson:"questionType"`
	Value        *int         `json:"value,omitempty" bson:"value,omitempty"`
	Distribution []int        `json:"distribution,omitempty" bson:"distribution,omitempty"`
}

type Submission struct {
	Version          int       `json:"version" bson:"version"`
	RoundRevision    int       `json:"roundRevision" bson:"roundRevision"`
	ReviewRevision   int       `json:"reviewRevision" bson:"reviewRevision"`
	CandidateVersion int       `json:"candidateVersion" bson:"candidateVersion"`
	Note             string    `json:"note" bson:"note"`
	IdempotencyKey   string    `json:"idempotencyKey,omitempty" bson:"idempotencyKey,omitempty"`
	ID               string    `json:"id" bson:"_id,omitempty"`
	ProjectID        string    `json:"projectId" bson:"projectId"`
	SubjectCode      string    `json:"subjectCode" bson:"subjectCode"`
	RoundNumber      int       `json:"roundNumber" bson:"roundNumber"`
	PanelistID       string    `json:"panelistId" bson:"panelistId"`
	PanelistName     string    `json:"panelistName" bson:"panelistName"`
	ItemID           string    `json:"itemId" bson:"itemId"`
	Answer           Answer    `json:"answer" bson:"answer"`
	Status           string    `json:"status" bson:"status"`
	UpdatedAt        time.Time `json:"updatedAt" bson:"updatedAt"`
}

type RoundExclusion struct {
	PanelistID string    `json:"panelistId" bson:"panelistId"`
	Reason     string    `json:"reason" bson:"reason"`
	ActorID    string    `json:"actorId" bson:"actorId"`
	CreatedAt  time.Time `json:"createdAt" bson:"createdAt"`
}

type SnapshotPanelist struct {
	PanelistID      string `json:"panelistId" bson:"panelistId"`
	PanelistName    string `json:"panelistName" bson:"panelistName"`
	Included        bool   `json:"included" bson:"included"`
	Active          bool   `json:"active" bson:"active"`
	Removed         bool   `json:"removed" bson:"removed"`
	ExclusionReason string `json:"exclusionReason,omitempty" bson:"exclusionReason,omitempty"`
}

// RoundMeasurement records the configured SEM and its unit at finalization. An empty unit denotes legacy percentage points.
// A present record with a nil SEM means no SEM was supplied for that round.
type RoundMeasurement struct {
	Unit string   `json:"unit,omitempty" bson:"unit,omitempty"`
	SEM  *float64 `json:"sem" bson:"sem"`
}

type RoundSnapshot struct {
	Measurement         *RoundMeasurement     `json:"measurement,omitempty" bson:"measurement,omitempty"`
	ScoringMethod       string                `json:"scoringMethod,omitempty" bson:"scoringMethod,omitempty"`
	Roster              []SnapshotPanelist    `json:"roster,omitempty" bson:"roster,omitempty"`
	ID                  string                `json:"id" bson:"id"`
	Revision            int                   `json:"revision" bson:"revision"`
	RoundNumber         int                   `json:"roundNumber" bson:"roundNumber"`
	SubjectCode         string                `json:"subjectCode" bson:"subjectCode"`
	PanelistIDs         []string              `json:"panelistIds" bson:"panelistIds"`
	Statistics          ItemResult            `json:"statistics" bson:"statistics"`
	ItemStatistics      map[string]ItemResult `json:"itemStatistics" bson:"itemStatistics"`
	Submissions         []Submission          `json:"submissions" bson:"submissions"`
	CandidateDefinition string                `json:"candidateDefinition" bson:"candidateDefinition"`
	CandidateVersion    int                   `json:"candidateVersion" bson:"candidateVersion"`
	RoundingPolicy      string                `json:"roundingPolicy" bson:"roundingPolicy"`
	CreatedAt           time.Time             `json:"createdAt" bson:"createdAt"`
}
