package service

import (
	"context"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/mongo"
	"time"

	"standard-setting/backend/internal/domain"
)

// New judgments use one integer. Persisted distributions remain readable in all rounds.
func preparePanelistAnswer(item domain.Item, answer *domain.Answer) error {
	if answer.Value == nil {
		return errors.New("masukkan satu angka bulat untuk butir ini")
	}
	answer.MaxScore = 0
	if item.QuestionType != domain.QuestionTypePG {
		answer.MaxScore = item.MaxScore
	}
	return validateItemAnswer(item, *answer)
}

func validateItemAnswer(item domain.Item, answer domain.Answer) error {
	if item.QuestionType != answer.QuestionType {
		return errors.New("jenis jawaban tidak sesuai butir")
	}
	if err := domain.ValidateAnswer(answer); err != nil {
		return err
	}
	if answer.QuestionType != domain.QuestionTypePG {
		if answer.Value != nil {
			if item.MaxScore < 1 || *answer.Value > item.MaxScore {
				return errors.New("skor harapan melampaui skor maksimum butir")
			}
			return nil
		}
		if item.MaxScore < 1 || len(answer.Distribution) != item.MaxScore+1 {
			return errors.New("jumlah kategori distribusi tidak sesuai skor maksimum butir")
		}
	}
	return nil
}

func (s *Service) openRound(ctx context.Context, projectID, subjectCode string, number int) (domain.Round, error) {
	rounds, err := s.store.ListRounds(ctx, projectID, subjectCode)
	if err != nil {
		return domain.Round{}, err
	}
	now := time.Now().UTC()
	for _, round := range rounds {
		if round.Number == number {
			if round.Status == "rolled_back" {
				round.Revision = domain.RoundRevision(round) + 1
				round.FinalSnapshot = nil
				round.Receipts = nil
				round.Starts = nil
			}
			round.Status = "active"
			round.FinalizedAt = nil
			round.FinalizedBy = ""
			round.UpdatedAt = now
			return round, s.store.SaveRound(ctx, round)
		}
	}
	round := domain.Round{ID: newID("round"), ProjectID: projectID, SubjectCode: subjectCode, Number: number, Revision: 1, Status: "active", CreatedAt: now, UpdatedAt: now}
	return round, s.store.SaveRound(ctx, round)
}

func nextRoundNumber(p domain.Project, subject domain.ProjectSubject, round domain.Round) int {
	if p.Status != domain.ProjectActive || round.Status != "finalized" || subject.FinalNBK != nil ||
		(p.SimulationEnabled && subject.PracticeStatus == "open") ||
		(p.PlannedRounds > 0 && round.Number >= p.PlannedRounds) {
		return 0
	}
	return round.Number + 1
}

func (s *Service) completeResponses(ctx context.Context, p domain.Project, subject domain.ProjectSubject, number int) ([]domain.Submission, []domain.Item, error) {
	users, err := s.store.ListUsers(ctx, p.ID)
	if err != nil {
		return nil, nil, err
	}
	rounds, err := s.store.ListRounds(ctx, p.ID, subject.Code)
	if err != nil {
		return nil, nil, err
	}
	var round domain.Round
	for _, candidate := range rounds {
		if candidate.Number == number {
			round = candidate
			break
		}
	}
	panelists, err := effectivePanelists(p, subject, users, round)
	if err != nil {
		return nil, nil, err
	}
	if len(panelists) == 0 {
		return nil, nil, errors.New("tidak ada panelis aktif untuk difinalisasi")
	}
	rows, err := s.store.ListSubmissions(ctx, p.ID, subject.Code, number, "")
	if err != nil {
		return nil, nil, err
	}
	byKey := map[string]domain.Submission{}
	for _, row := range rows {
		if row.Status == "saved" {
			byKey[row.PanelistID+"\x00"+row.ItemID] = row
		}
	}
	items := []domain.Item{}
	valid := []domain.Submission{}
	if p.WorkflowVersion >= 1 {
		for _, u := range panelists {
			userRows := []domain.Submission{}
			for _, row := range rows {
				if row.PanelistID == u.ID {
					userRows = append(userRows, row)
				}
			}
			if !receiptMatches(receiptFor(round, u.ID, subject.CandidateVersion), userRows, subject.ItemIDs) {
				return nil, nil, fmt.Errorf("%s belum menyelesaikan putaran", u.Name)
			}
		}
	}
	for _, itemID := range subject.ItemIDs {
		item, err := s.store.GetItem(ctx, itemID)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, item)
		for _, user := range panelists {
			row, exists := byKey[user.ID+"\x00"+itemID]
			if !exists || validateItemAnswer(item, row.Answer) != nil || !domain.SubmissionReviewed(row, round) || (p.FeatureVersion >= 1 && row.CandidateVersion != subject.CandidateVersion) {
				return nil, nil, fmt.Errorf("penilaian %s untuk %s belum lengkap/valid", user.Name, itemID)
			}
			valid = append(valid, row)
		}
	}
	if len(items) == 0 {
		return nil, nil, errors.New("tidak ada ID butir untuk difinalisasi")
	}
	return valid, items, nil
}

func (s *Service) RoundAction(ctx context.Context, projectID, subjectCode, action, confirmation, userID string, expected ...int) (domain.Round, error) {
	var result domain.Round
	err := s.store.WithTransaction(ctx, func(tx context.Context) error {
		p, err := s.store.GetProject(tx, projectID)
		if err != nil {
			return err
		}
		if p.Status != domain.ProjectActive {
			return errors.New("proyek sudah tidak aktif")
		}
		subject, err := subjectOf(p, subjectCode)
		if err != nil {
			return err
		}
		pic, picErr := s.store.FindByID(tx, userID)
		if picErr != nil || !pic.Active || pic.Removed || subject.PICUserID != userID {
			return errors.New("akun bukan PIC mapel ini")
		}
		if (p.SimulationEnabled && subject.PracticeStatus == "open") || subject.FinalNBK != nil {
			return errors.New("latihan masih dibuka atau NBK sudah dikunci")
		}
		current, err := s.store.CurrentRound(tx, projectID, subjectCode)
		if errors.Is(err, mongo.ErrNoDocuments) && (action == "rollback" || action == "start") {
			history, e := s.store.ListRounds(tx, projectID, subjectCode)
			if e != nil {
				return e
			}
			for _, r := range history {
				if r.Status == "finalized" && r.Number > current.Number {
					current = r
				}
			}
			if current.Status == "finalized" {
				err = nil
			}
		}
		if err != nil {
			return err
		}
		if len(expected) > 0 && expected[0] != current.Number {
			return ErrRevisionConflict
		}
		if (len(expected) > 1 && expected[1] != 0 && expected[1] != domain.RoundRevision(current)) || (domain.RoundRevision(current) > 1 && (len(expected) < 2 || expected[1] == 0)) {
			return ErrRevisionConflict
		}
		if err := s.store.TouchProject(tx, projectID); err != nil {
			return err
		}
		now := time.Now().UTC()
		switch action {
		case "finalize":
			if confirmation != "FINALISASI PUTARAN" {
				return errors.New("konfirmasi finalisasi tidak sesuai")
			}
			snapshot, err := s.freezeRound(tx, p, subject, current)
			if err != nil {
				return err
			}
			current.Revision = domain.RoundRevision(current)
			current.FinalSnapshot = &snapshot
			current.Snapshots = append(current.Snapshots, snapshot)
			current.Status = "finalized"
			current.FinalizedAt = &now
			current.FinalizedBy = userID
			current.UpdatedAt = now
			if err := s.store.SaveRound(tx, current); err != nil {
				return err
			}
			result = current
		case "start":
			if confirmation != "MULAI PUTARAN" {
				return errors.New("konfirmasi mulai putaran tidak sesuai")
			}
			if len(expected) < 2 || expected[1] < 1 {
				return ErrRevisionConflict
			}
			next := nextRoundNumber(p, subject, current)
			if next == 0 {
				return errors.New("tidak ada putaran berikutnya yang dapat dimulai")
			}
			result, err = s.openRound(tx, projectID, subjectCode, next)
			if err != nil {
				return err
			}
		case "rollback":
			if confirmation != "ROLLBACK PUTARAN" {
				return errors.New("konfirmasi rollback tidak sesuai")
			}
			if current.Status == "finalized" {
				result, err = s.openRound(tx, projectID, subjectCode, current.Number)
				if err != nil {
					return err
				}
				result.Revision = domain.RoundRevision(current) + 1
				result.FinalSnapshot = nil
				result.Receipts = nil
				result.Starts = nil
				result.UpdatedAt = now
				if err = s.store.SaveRound(tx, result); err != nil {
					return err
				}
				break
			}
			if current.Number <= 1 {
				return errors.New("putaran pertama tidak dapat di-rollback")
			}
			current.Status = "rolled_back"
			current.UpdatedAt = now
			if err := s.store.SaveRound(tx, current); err != nil {
				return err
			}
			result, err = s.openRound(tx, projectID, subjectCode, current.Number-1)
			if err != nil {
				return err
			}
			result.Revision = domain.RoundRevision(result) + 1
			result.FinalSnapshot = nil
			result.Receipts = nil
			result.Starts = nil
			result.UpdatedAt = now
			if err = s.store.SaveRound(tx, result); err != nil {
				return err
			}
		default:
			return errors.New("aksi putaran tidak didukung")
		}
		if err := s.recordAudit(tx, userID, current.ID, projectID, "round_"+action); err != nil {
			return err
		}
		// A shared project write serializes round changes against project completion.
		p.UpdatedAt = now
		return s.store.SaveProject(tx, p)
	})
	return result, err
}

// Public round metadata never includes frozen answers belonging to other panelists.
func publicRound(r domain.Round) domain.Round {
	r.FinalSnapshot = nil
	r.Snapshots = nil
	r.ExcludedPanelists = nil
	r.Receipts = nil
	r.Starts = nil
	r.Revision = domain.RoundRevision(r)
	return r
}

type PanelistForm struct {
	PGKRecode            []int                                            `json:"pgkRecode,omitempty"`
	PGKScoreMappings     []domain.PGKScoreMapping                         `json:"pgkScoreMappings"`
	AnswerInstructions   map[domain.QuestionType]domain.AnswerInstruction `json:"answerInstructions"`
	ReviewRangeThreshold int                                              `json:"reviewRangeThreshold"`
	QuestionInstructions map[domain.QuestionType]string                   `json:"questionInstructions"`
	ShowExamples         map[domain.QuestionType]bool                     `json:"tampilkan_soal_contoh"`
	RoundReview          *RoundReview                                     `json:"roundReview"`
	RoundOutcomes        []RoundOutcome                                   `json:"roundOutcomes"`
	RoundStartRequired   bool                                             `json:"roundStartRequired"`
	RoundStartedAt       *time.Time                                       `json:"roundStartedAt"`
	DiscussionNotes      []domain.DiscussionNote                          `json:"discussionNotes"`
	SubmittedAt          *time.Time                                       `json:"submittedAt"`
	AllRoundsDone        bool                                             `json:"allRoundsDone"`
	NextRoundNumber      int                                              `json:"nextRoundNumber,omitempty"`
	Project              domain.Project                                   `json:"project"`
	Subject              domain.ProjectSubject                            `json:"subject"`
	Round                domain.Round                                     `json:"round"`
	Items                []domain.Item                                    `json:"items"`
	Submissions          []domain.Submission                              `json:"submissions"`
	History              []domain.Round                                   `json:"history"`
	PreviousSubmissions  []domain.Submission                              `json:"previousSubmissions"`
	PreviousRound        *int                                             `json:"previousRound"`
	ReadOnly             bool                                             `json:"readOnly"`
	Feedback             []ItemFeedback                                   `json:"feedback"`
	PeriodMessage        string                                           `json:"periodMessage"`
}

func (s *Service) PanelistForm(ctx context.Context, userID, projectID, subjectCode string) (PanelistForm, error) {
	p, err := s.store.GetProject(ctx, projectID)
	if err != nil {
		return PanelistForm{}, err
	}
	if p.Status == domain.ProjectDraft {
		return PanelistForm{}, errors.New("proyek masih Draft; penilaian belum dibuka")
	}
	subject, err := subjectOf(p, subjectCode)
	if err != nil {
		return PanelistForm{}, err
	}
	u, err := s.store.FindByID(ctx, userID)
	if err != nil || !u.Active || u.Removed || u.Role != domain.RolePanelist || u.ProjectID != projectID || u.SubjectCode != subjectCode || !contains(subject.PanelistUserIDs, userID) {
		return PanelistForm{}, errors.New("panelis tidak ditugaskan pada proyek/mapel ini")
	}
	if err := s.contactPolicy(ctx, userID); err != nil {
		return PanelistForm{}, err
	}
	history, err := s.store.ListRounds(ctx, projectID, subjectCode)
	if err != nil {
		return PanelistForm{}, err
	}
	round, err := s.displayRound(ctx, p, subjectCode, history)
	if err != nil {
		return PanelistForm{}, err
	}
	items, err := s.store.ListItems(ctx, subjectCode, projectID, false)
	if err != nil {
		return PanelistForm{}, err
	}
	ordered := []domain.Item{}
	for _, id := range subject.ItemIDs {
		for _, item := range items {
			if item.ID == id {
				ordered = append(ordered, item)
			}
		}
	}
	rows, err := s.store.ListSubmissions(ctx, projectID, subjectCode, round.Number, userID)
	if err != nil {
		return PanelistForm{}, err
	}
	previous := []domain.Submission{}
	var previousRound *int
	for _, prior := range history {
		if prior.Status != "finalized" || prior.Number != round.Number-1 {
			continue
		}
		if prior.FinalSnapshot != nil && prior.FinalSnapshot.Revision != domain.RoundRevision(prior) {
			continue
		}
		n := prior.Number
		previousRound = &n
		if prior.FinalSnapshot != nil {
			for _, row := range prior.FinalSnapshot.Submissions {
				if row.PanelistID == userID {
					previous = append(previous, row)
				}
			}
		} else {
			previous, err = s.store.ListSubmissions(ctx, projectID, subjectCode, n, userID)
		}
		break
	}
	if err != nil {
		return PanelistForm{}, err
	}
	feedback := s.feedback(ctx, userID, p, subject, round, history)
	receipt := receiptFor(round, userID, subject.CandidateVersion)
	var submittedAt *time.Time
	if receipt != nil {
		submittedAt = receipt.SubmittedAt
	}
	nextRound := nextRoundNumber(p, subject, round)
	allDone := round.Status != "active" && nextRound == 0
	readOnly := !domain.ProjectWritable(p, time.Now().UTC()) || roundExcluded(round, userID) || round.Status != "active" || submittedAt != nil || (p.SimulationEnabled && subject.PracticeStatus == "open") || subject.FinalNBK != nil
	message := ""
	if !domain.ProjectWritable(p, time.Now().UTC()) {
		message = ErrPeriodClosed.Error()
	}
	if roundExcluded(round, userID) {
		message = "Anda dikeluarkan dari putaran ini oleh PIC; jawaban tetap tersimpan."
	}
	review, outcomes, err := s.roundResults(ctx, userID, p, subject, round, history)
	if err != nil {
		return PanelistForm{}, err
	}
	discussionNotes := []domain.DiscussionNote{}
	if st, ok := s.store.(discussionNoteStore); ok {
		discussionNotes, err = st.ListDiscussionNotes(ctx, userID, projectID, subjectCode, round.Number, domain.RoundRevision(round))
		if err != nil {
			return PanelistForm{}, err
		}
	}
	var startedAt *time.Time
	for _, start := range round.Starts {
		if start.PanelistID == userID && start.RoundRevision == domain.RoundRevision(round) {
			at := start.StartedAt
			startedAt = &at
			break
		}
	}
	startRequired := !readOnly && round.Number > 1 && domain.RoundRevision(round) == 1 && review != nil && len(rows) == 0 && startedAt == nil
	questionConfig, err := s.QuestionInstructions(ctx)
	if err != nil {
		return PanelistForm{}, err
	}
	for i := range history {
		history[i] = publicRound(history[i])
	}
	return PanelistForm{
		PGKRecode: questionConfig.PGKRecode, PGKScoreMappings: questionConfig.PGKScoreMappings,
		AnswerInstructions:   questionConfig.AnswerInstructions,
		ReviewRangeThreshold: questionConfig.ReviewRangeThreshold, ShowExamples: questionConfig.ShowExamples,
		QuestionInstructions: questionConfig.Instructions, RoundReview: review, RoundOutcomes: outcomes,
		RoundStartRequired: startRequired, RoundStartedAt: startedAt, DiscussionNotes: discussionNotes,
		SubmittedAt: submittedAt, AllRoundsDone: allDone, NextRoundNumber: nextRound, Project: p, Subject: subject, Round: publicRound(round),
		Items: ordered, Submissions: rows, History: history, PreviousSubmissions: previous,
		PreviousRound: previousRound, ReadOnly: readOnly, Feedback: feedback, PeriodMessage: message,
	}, nil
}

func (s *Service) SaveSubmission(ctx context.Context, userID, name, projectID, subjectCode string, number int, itemID string, answer domain.Answer) (domain.Submission, error) {
	return s.SaveSubmissionWithOptions(ctx, userID, name, projectID, subjectCode, number, itemID, answer, SubmissionOptions{legacy: true})
}

func (s *Service) CompleteProject(ctx context.Context, id, confirmation string) (domain.Project, error) {
	if confirmation != "SELESAIKAN PROYEK" {
		return domain.Project{}, errors.New("konfirmasi penyelesaian proyek tidak sesuai")
	}
	var result domain.Project
	err := s.store.WithTransaction(ctx, func(tx context.Context) error {
		p, err := s.store.GetProject(tx, id)
		if err != nil {
			return err
		}
		if p.Status != domain.ProjectActive {
			return errors.New("hanya proyek aktif yang dapat diselesaikan")
		}
		if len(p.Subjects) == 0 {
			return errors.New("proyek belum memiliki mata pelajaran")
		}
		now := time.Now().UTC()
		for _, subject := range p.Subjects {
			history, err := s.store.ListRounds(tx, id, subject.Code)
			if err != nil {
				return err
			}
			if p.WorkflowVersion >= 1 && subject.FinalNBK == nil {
				return fmt.Errorf("NBK final %s belum ditetapkan", subject.Name)
			}
			var final domain.Round
			for _, round := range history {
				if round.Status == "finalized" && ((subject.FinalNBK == nil && round.Number > final.Number) || (subject.FinalNBK != nil && round.FinalSnapshot != nil && round.FinalSnapshot.ID == subject.FinalNBK.SnapshotID)) {
					final = round
				}
			}
			if final.Number == 0 {
				return fmt.Errorf("mapel %s belum memiliki putaran yang difinalisasi", subject.Name)
			}
			current, err := s.displayRound(tx, p, subject.Code, history)
			if err != nil {
				return err
			}
			pending := []domain.Submission{}
			if current.Status == "active" {
				pending, err = s.store.ListSubmissions(tx, id, subject.Code, current.Number, "")
			}
			if err != nil {
				return err
			}
			users, err := s.store.ListUsers(tx, p.ID)
			if err != nil {
				return err
			}
			active, err := effectivePanelists(p, subject, users, current)
			if err != nil {
				return err
			}
			activeIDs := map[string]bool{}
			for _, u := range active {
				activeIDs[u.ID] = true
			}
			for _, row := range pending {
				if activeIDs[row.PanelistID] {
					return errors.New("putaran aktif masih memiliki respons yang belum difinalisasi")
				}
			}
			var rows []domain.Submission
			var items []domain.Item
			if final.FinalSnapshot != nil {
				rows = final.FinalSnapshot.Submissions
				for _, itemID := range subject.ItemIDs {
					item, e := s.store.GetItem(tx, itemID)
					if e != nil {
						return e
					}
					items = append(items, item)
				}
			} else {
				rows, items, err = s.completeResponses(tx, p, subject, final.Number)
				if err != nil {
					return err
				}
			}
			for i := range items {
				values := []float64{}
				for _, row := range rows {
					if row.ItemID == items[i].ID {
						values = append(values, responseValue(row.Answer, items[i].MaxScore))
					}
				}
				stats := calculateStatistics(values)
				for _, row := range rows {
					if row.ItemID == items[i].ID && !contains(stats.PanelistIDs, row.PanelistID) {
						stats.PanelistIDs = append(stats.PanelistIDs, row.PanelistID)
					}
				}
				stats.RoundNumber = final.Number
				stats.CompletedAt = now
				if final.FinalSnapshot != nil {
					stats = final.FinalSnapshot.ItemStatistics[items[i].ID]
				}
				stats.SubjectCode = subject.Code
				items[i].FinalResult = &stats
				items[i].ReadOnly = true
				items[i].UsageStatus = domain.ItemTested
				items[i].UpdatedAt = now
			}
			if err := s.store.SaveProjectItemResults(tx, p.ID, p.Name, items); err != nil {
				return err
			}
			if current.Status == "active" {
				current.Status = "closed"
			}
			current.UpdatedAt = now
			if err := s.store.SaveRound(tx, current); err != nil {
				return err
			}
		}
		p.Status = domain.ProjectCompleted
		p.CompletedAt = &now
		p.UpdatedAt = now
		if err := s.store.SaveProject(tx, p); err != nil {
			return err
		}
		result = p
		return nil
	})
	return result, err
}

type ItemResultDetail struct {
	Item              domain.Item         `json:"item"`
	Statistics        *domain.ItemResult  `json:"statistics"`
	Responses         []domain.Submission `json:"responses"`
	ResultSubjectName string              `json:"resultSubjectName,omitempty"`
	Warning           string              `json:"warning,omitempty"`
}

func (s *Service) ItemResult(ctx context.Context, id string) (ItemResultDetail, error) {
	item, err := s.store.GetItem(ctx, id)
	if err != nil {
		return ItemResultDetail{}, err
	}
	if item.UsageStatus != domain.ItemTested {
		return ItemResultDetail{}, errors.New("hasil hanya tersedia untuk ID butir yang sudah diuji")
	}
	result := ItemResultDetail{Item: item, Statistics: item.FinalResult, Responses: []domain.Submission{}}
	if item.FinalResult == nil || item.FinalResult.RoundNumber < 1 {
		result.Statistics = nil
		result.Warning = "Snapshot putaran final belum tersedia untuk data historis ini."
		return result, nil
	}
	// The bank subject remains the item's origin. Responses belong to the project assignment.
	subjectCode := item.FinalResult.SubjectCode
	if subjectCode == "" {
		subjectCode = item.SubjectCode
	}
	project, err := s.store.GetProject(ctx, item.ProjectID)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return ItemResultDetail{}, err
	}
	for _, subject := range project.Subjects {
		if item.FinalResult.SubjectCode != "" && subject.Code != item.FinalResult.SubjectCode {
			continue
		}
		if contains(subject.ItemIDs, id) {
			subjectCode = subject.Code
			result.ResultSubjectName = subject.Name
			break
		}
	}
	rows, err := s.store.ListSubmissions(ctx, item.ProjectID, subjectCode, item.FinalResult.RoundNumber, "")
	if err != nil {
		return ItemResultDetail{}, err
	}
	users, err := s.store.ListUsers(ctx, item.ProjectID)
	if err != nil {
		return ItemResultDetail{}, err
	}
	active := map[string]bool{}
	for _, u := range users {
		if u.Active && !u.Removed && u.Role == domain.RolePanelist && u.SubjectCode == subjectCode {
			active[u.ID] = true
		}
	}
	for _, row := range rows {
		if row.ItemID == id && active[row.PanelistID] && (len(item.FinalResult.PanelistIDs) == 0 || contains(item.FinalResult.PanelistIDs, row.PanelistID)) {
			result.Responses = append(result.Responses, row)
		}
	}
	if len(item.FinalResult.PanelistIDs) == 0 {
		result.Warning = "Snapshot historis belum menyimpan identitas panelis pembentuk statistik; baris berikut adalah respons putaran final dari peserta yang saat ini aktif."
	} else if len(result.Responses) != item.FinalResult.PanelistCount {
		result.Warning = "Statistik final adalah snapshot historis; baris peserta nonaktif atau dihapus tidak ditampilkan."
	}
	return result, nil
}
