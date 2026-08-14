package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"teching_platform/api/db"
	"teching_platform/api/utils"
	"teching_platform/models"
)

type sessionAnswerInput struct {
	QuestionID int64  `json:"questionId,string"`
	Answer     string `json:"answer"`
}

type sessionAnswersBody struct {
	QuestionID int64               `json:"questionId,string"`
	Answer     string              `json:"answer"`
	Answers    []sessionAnswerInput `json:"answers"`
	Presence   string              `json:"presence"`
}

func currentInstructor(r *http.Request) (*models.Instructor, bool) {
	user := r.Context().Value("currentUser")
	if inst, ok := user.(models.Instructor); ok && inst.ID != 0 {
		return &inst, true
	}
	return nil, false
}

func currentStudent(r *http.Request) (*models.Student, bool) {
	user := r.Context().Value("currentUser")
	if student, ok := user.(models.Student); ok && student.ID != 0 {
		return &student, true
	}
	return nil, false
}

func parseIDParam(w http.ResponseWriter, raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func loadSession(id int64, preloads ...string) (models.Session, error) {
	session := models.Session{}
	q := db.DB.Model(&models.Session{})
	for _, p := range preloads {
		q = q.Preload(p)
	}
	err := q.Where("id = ?", id).First(&session).Error
	return session, err
}

func sessionMaxStep(session models.Session) int {
	if session.QuizID != nil && *session.QuizID > 0 {
		return 1
	}
	return 0
}

func canControlSession(instructor *models.Instructor, session models.Session) bool {
	if instructor == nil {
		return false
	}
	if session.CreatedBy == instructor.ID {
		return true
	}
	if session.Class != nil && session.Class.InstructorID != nil && *session.Class.InstructorID == instructor.ID {
		return true
	}
	if session.ClassID != 0 {
		class := models.Class{}
		if err := db.DB.Where("id = ?", session.ClassID).First(&class).Error; err == nil {
			if class.InstructorID != nil && *class.InstructorID == instructor.ID {
				return true
			}
		}
	}
	return false
}

func isClassStudent(classID, studentID int64) bool {
	var count int64
	db.DB.Model(&models.ClassStudent{}).
		Where("class_id = ? AND student_id = ?", classID, studentID).
		Count(&count)
	return count > 0
}

func parseDayBound(raw string, endOfDay bool) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		if endOfDay {
			return t.Add(24*time.Hour - time.Nanosecond), true
		}
		return t, true
	}
	return time.Time{}, false
}

func publicQuiz(quiz *models.Quiz) *models.Quiz {
	if quiz == nil {
		return nil
	}
	out := *quiz
	questions := make([]models.Quetion, len(quiz.Quetions))
	for i, q := range quiz.Quetions {
		copyQ := q
		copyQ.Answer = nil
		copyQ.Comment = nil
		opts := make([]models.QOption, len(q.Options))
		for j, opt := range q.Options {
			clean := opt
			clean.IsTrue = false
			clean.Explain = ""
			clean.Answer = ""
			opts[j] = clean
		}
		copyQ.Options = opts
		questions[i] = copyQ
	}
	out.Quetions = questions
	return &out
}

func gradeAnswer(question models.Quetion, answer string) bool {
	trimmed := strings.TrimSpace(answer)
	if trimmed == "" {
		return false
	}
	switch question.Type {
	case models.Option:
		for _, opt := range question.Options {
			if !opt.IsTrue {
				continue
			}
			if strings.EqualFold(trimmed, opt.Text) || strconv.FormatUint(uint64(opt.ID), 10) == trimmed {
				return true
			}
		}
	case models.MultipleOptions:
		parts := strings.Split(trimmed, ",")
		want := map[string]bool{}
		for _, opt := range question.Options {
			if opt.IsTrue {
				want[strings.ToLower(strings.TrimSpace(opt.Text))] = true
				want[strconv.FormatUint(uint64(opt.ID), 10)] = true
			}
		}
		matched := 0
		for _, part := range parts {
			key := strings.ToLower(strings.TrimSpace(part))
			if want[key] {
				matched++
			}
		}
		trueCount := 0
		for _, opt := range question.Options {
			if opt.IsTrue {
				trueCount++
			}
		}
		return trueCount > 0 && matched == trueCount
	default:
		for _, expected := range question.Answer {
			if strings.EqualFold(strings.TrimSpace(expected), trimmed) {
				return true
			}
		}
	}
	return false
}

func upsertParticipant(sessionID, studentID int64, presence string) (models.SessionParticipant, error) {
	if presence == "" {
		presence = models.PresenceInRoom
	}
	participant := models.SessionParticipant{}
	err := db.DB.Where("session_id = ? AND student_id = ?", sessionID, studentID).First(&participant).Error
	if err == nil {
		if participant.Presence != presence {
			participant.Presence = presence
			db.DB.Model(&participant).Update("presence", presence)
		}
		return participant, nil
	}
	participant = models.SessionParticipant{
		SessionID: sessionID,
		StudentID: studentID,
		JoinedAt:  time.Now(),
		Presence:  presence,
	}
	err = db.DB.Create(&participant).Error
	return participant, err
}

func CreateSession(w http.ResponseWriter, r *http.Request) {
	instructor, ok := currentInstructor(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "instructor only"}, http.StatusForbidden)
		return
	}

	session := models.Session{}
	if err := json.NewDecoder(r.Body).Decode(&session); err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	if session.ClassID == 0 {
		utils.SendErrorResponse(w, map[string]string{"error": "classId is required"}, http.StatusBadRequest)
		return
	}
	class := models.Class{}
	if err := db.DB.Where("id = ?", session.ClassID).First(&class).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "class not found"}, http.StatusNotFound)
		return
	}
	if session.Title == "" {
		session.Title = class.Name
	}
	if session.Mode == "" {
		session.Mode = models.SessionModeInClass
	}
	session.Status = models.SessionScheduled
	session.CurrentStep = 0
	session.CreatedBy = instructor.ID
	session.StartedAt = nil
	session.EndedAt = nil

	if err := db.DB.Create(&session).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	created, _ := loadSession(session.ID, "Class", "Lesson", "Quiz", "PrepCourse", "FollowUpAssignment")
	utils.SendOkResponse(w, created)
}

func GetSessionList(w http.ResponseWriter, r *http.Request) {
	instructor, ok := currentInstructor(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "instructor only"}, http.StatusForbidden)
		return
	}

	query := r.URL.Query()
	classID := query.Get("class_id")
	if classID == "" {
		classID = query.Get("classId")
	}

	q := db.DB.Model(&models.Session{}).Preload("Class").Preload("Lesson").Preload("Quiz")
	if classID != "" {
		q = q.Where("class_id = ?", classID)
	} else {
		q = q.Where("created_by = ?", instructor.ID)
	}
	if from, ok := parseDayBound(query.Get("from"), false); ok {
		q = q.Where("COALESCE(scheduled_at, created_at) >= ?", from)
	}
	if to, ok := parseDayBound(query.Get("to"), true); ok {
		q = q.Where("COALESCE(scheduled_at, created_at) <= ?", to)
	}

	sessions := []models.Session{}
	if err := q.Order("scheduled_at desc, id desc").Find(&sessions).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, sessions)
}

func GetSession(w http.ResponseWriter, r *http.Request) {
	instructor, ok := currentInstructor(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "instructor only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id, "Class", "Lesson.Material", "Quiz.Quetions.Options", "PrepCourse", "FollowUpAssignment")
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if !canControlSession(instructor, session) {
		utils.SendErrorResponse(w, map[string]string{"error": "forbidden"}, http.StatusForbidden)
		return
	}
	utils.SendOkResponse(w, map[string]interface{}{
		"session":  session,
		"maxStep":  sessionMaxStep(session),
		"stepType": stepTypeFor(session),
	})
}

func stepTypeFor(session models.Session) string {
	if session.Status == models.SessionScheduled {
		return "waiting"
	}
	if session.CurrentStep >= 1 && session.QuizID != nil && *session.QuizID > 0 {
		return "check"
	}
	return "explain"
}

func StartSession(w http.ResponseWriter, r *http.Request) {
	mutateSessionStatus(w, r, models.SessionLive)
}

func EndSession(w http.ResponseWriter, r *http.Request) {
	mutateSessionStatus(w, r, models.SessionEnded)
}

func mutateSessionStatus(w http.ResponseWriter, r *http.Request, next string) {
	instructor, ok := currentInstructor(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "instructor only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id, "Class")
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if !canControlSession(instructor, session) {
		utils.SendErrorResponse(w, map[string]string{"error": "forbidden"}, http.StatusForbidden)
		return
	}

	now := time.Now()
	updates := map[string]interface{}{"status": next}
	switch next {
	case models.SessionLive:
		if session.Status == models.SessionEnded {
			utils.SendErrorResponse(w, map[string]string{"error": "session already ended"}, http.StatusConflict)
			return
		}
		if session.Status == models.SessionLive {
			utils.SendOkResponse(w, session)
			return
		}
		updates["started_at"] = now
	case models.SessionEnded:
		if session.Status == models.SessionEnded {
			utils.SendOkResponse(w, session)
			return
		}
		updates["ended_at"] = now
	}

	if err := db.DB.Model(&session).Updates(updates).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	updated, _ := loadSession(id, "Class", "Lesson", "Quiz")
	utils.SendOkResponse(w, updated)
}

func NextSessionStep(w http.ResponseWriter, r *http.Request) {
	instructor, ok := currentInstructor(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "instructor only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id, "Class")
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if !canControlSession(instructor, session) {
		utils.SendErrorResponse(w, map[string]string{"error": "forbidden"}, http.StatusForbidden)
		return
	}
	if session.Status != models.SessionLive {
		utils.SendErrorResponse(w, map[string]string{"error": "session is not live"}, http.StatusConflict)
		return
	}
	max := sessionMaxStep(session)
	if session.CurrentStep < max {
		if err := db.DB.Model(&session).Update("current_step", session.CurrentStep+1).Error; err != nil {
			utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
	}
	updated, _ := loadSession(id, "Class", "Lesson", "Quiz.Quetions.Options")
	utils.SendOkResponse(w, map[string]interface{}{
		"session":  updated,
		"maxStep":  sessionMaxStep(updated),
		"stepType": stepTypeFor(updated),
	})
}

func GetSessionRoster(w http.ResponseWriter, r *http.Request) {
	instructor, ok := currentInstructor(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "instructor only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id, "Class")
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if !canControlSession(instructor, session) {
		utils.SendErrorResponse(w, map[string]string{"error": "forbidden"}, http.StatusForbidden)
		return
	}

	participants := []models.SessionParticipant{}
	db.DB.Preload("Student").Where("session_id = ?", id).Order("joined_at asc").Find(&participants)

	answers := []models.SessionAnswer{}
	db.DB.Preload("Student").Where("session_id = ?", id).Order("submitted_at asc").Find(&answers)

	answeredStudents := map[int64]bool{}
	correct := 0
	wrongByQuestion := map[int64]int{}
	for _, a := range answers {
		answeredStudents[a.StudentID] = true
		if a.IsCorrect {
			correct++
		} else {
			wrongByQuestion[a.QuestionID]++
		}
	}

	utils.SendOkResponse(w, map[string]interface{}{
		"participants": participants,
		"answers":      answers,
		"stats": map[string]interface{}{
			"joined":          len(participants),
			"answered":        len(answeredStudents),
			"correctAnswers":  correct,
			"totalAnswers":    len(answers),
			"wrongByQuestion": wrongByQuestion,
		},
	})
}

func JoinSession(w http.ResponseWriter, r *http.Request) {
	student, ok := currentStudent(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "student only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if session.Status == models.SessionEnded {
		utils.SendErrorResponse(w, map[string]string{"error": "session has ended"}, http.StatusConflict)
		return
	}
	if session.Status != models.SessionLive {
		utils.SendErrorResponse(w, map[string]string{"error": "session is not live"}, http.StatusConflict)
		return
	}
	if !isClassStudent(session.ClassID, student.ID) {
		utils.SendErrorResponse(w, map[string]string{"error": "not on this class roster"}, http.StatusForbidden)
		return
	}

	body := sessionAnswersBody{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	participant, err := upsertParticipant(session.ID, student.ID, body.Presence)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, participant)
}

func GetSessionLive(w http.ResponseWriter, r *http.Request) {
	student, ok := currentStudent(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "student only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id, "Lesson.Material", "Quiz.Quetions.Options", "FollowUpAssignment", "PrepCourse")
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if !isClassStudent(session.ClassID, student.ID) {
		utils.SendErrorResponse(w, map[string]string{"error": "not on this class roster"}, http.StatusForbidden)
		return
	}
	if session.Status == models.SessionLive {
		_, _ = upsertParticipant(session.ID, student.ID, models.PresenceInRoom)
	}

	step := stepTypeFor(session)
	payload := map[string]interface{}{
		"id":                     session.ID,
		"title":                  session.Title,
		"status":                 session.Status,
		"mode":                   session.Mode,
		"currentStep":            session.CurrentStep,
		"classId":                session.ClassID,
		"stepType":               step,
		"followUpAssignment":     nil,
		"prepCourse":             nil,
	}
	if session.Status == models.SessionEnded {
		payload["followUpAssignment"] = session.FollowUpAssignment
	}
	if session.Status == models.SessionScheduled {
		payload["prepCourse"] = session.PrepCourse
		utils.SendOkResponse(w, payload)
		return
	}

	switch step {
	case "check":
		payload["quiz"] = publicQuiz(session.Quiz)
	default:
		if session.Lesson != nil {
			payload["lesson"] = session.Lesson
		}
	}

	myAnswers := []models.SessionAnswer{}
	db.DB.Where("session_id = ? AND student_id = ?", session.ID, student.ID).Find(&myAnswers)
	payload["myAnswers"] = myAnswers
	utils.SendOkResponse(w, payload)
}

func SubmitSessionAnswers(w http.ResponseWriter, r *http.Request) {
	student, ok := currentStudent(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "student only"}, http.StatusForbidden)
		return
	}
	id, ok := parseIDParam(w, r.PathValue("id"))
	if !ok {
		return
	}
	session, err := loadSession(id, "Quiz.Quetions.Options")
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "session not found"}, http.StatusNotFound)
		return
	}
	if session.Status != models.SessionLive {
		utils.SendErrorResponse(w, map[string]string{"error": "session is not live"}, http.StatusConflict)
		return
	}
	if stepTypeFor(session) != "check" {
		utils.SendErrorResponse(w, map[string]string{"error": "check is not open"}, http.StatusConflict)
		return
	}
	if !isClassStudent(session.ClassID, student.ID) {
		utils.SendErrorResponse(w, map[string]string{"error": "not on this class roster"}, http.StatusForbidden)
		return
	}

	body := sessionAnswersBody{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	inputs := body.Answers
	if body.QuestionID != 0 {
		inputs = append(inputs, sessionAnswerInput{QuestionID: body.QuestionID, Answer: body.Answer})
	}
	if len(inputs) == 0 {
		utils.SendErrorResponse(w, map[string]string{"error": "answer is required"}, http.StatusBadRequest)
		return
	}

	questions := map[int64]models.Quetion{}
	if session.Quiz != nil {
		for _, q := range session.Quiz.Quetions {
			questions[q.ID] = q
		}
	}

	saved := []models.SessionAnswer{}
	for _, input := range inputs {
		question, exists := questions[input.QuestionID]
		if !exists {
			utils.SendErrorResponse(w, map[string]string{"error": "question is not part of this check"}, http.StatusBadRequest)
			return
		}
		row := models.SessionAnswer{}
		now := time.Now()
		correct := gradeAnswer(question, input.Answer)
		err := db.DB.Where("session_id = ? AND student_id = ? AND question_id = ?", session.ID, student.ID, input.QuestionID).
			First(&row).Error
		if err == nil {
			row.Answer = input.Answer
			row.IsCorrect = correct
			row.SubmittedAt = now
			if err := db.DB.Save(&row).Error; err != nil {
				utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
				return
			}
		} else {
			row = models.SessionAnswer{
				SessionID:   session.ID,
				StudentID:   student.ID,
				QuestionID:  input.QuestionID,
				Answer:      input.Answer,
				IsCorrect:   correct,
				SubmittedAt: now,
			}
			if err := db.DB.Create(&row).Error; err != nil {
				utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
				return
			}
		}
		saved = append(saved, row)
	}
	utils.SendOkResponse(w, saved)
}

func GetMySessions(w http.ResponseWriter, r *http.Request) {
	student, ok := currentStudent(r)
	if !ok {
		utils.SendErrorResponse(w, map[string]string{"error": "student only"}, http.StatusForbidden)
		return
	}

	memberships := []models.ClassStudent{}
	if err := db.DB.Where("student_id = ?", student.ID).Find(&memberships).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	classIDs := make([]int64, 0, len(memberships))
	for _, m := range memberships {
		classIDs = append(classIDs, m.ClassId)
	}

	live := []models.Session{}
	scheduled := []models.Session{}
	prep := []models.Session{}
	followUp := []models.Session{}
	if len(classIDs) == 0 {
		utils.SendOkResponse(w, map[string]interface{}{
			"live":      live,
			"scheduled": scheduled,
			"prep":      prep,
			"followUp":  followUp,
		})
		return
	}

	q := db.DB.Where("class_id IN ?", classIDs).
		Preload("Class").
		Preload("Lesson").
		Preload("PrepCourse").
		Preload("FollowUpAssignment")

	all := []models.Session{}
	if err := q.Order("scheduled_at desc, id desc").Find(&all).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	for _, session := range all {
		switch session.Status {
		case models.SessionLive:
			live = append(live, session)
		case models.SessionScheduled:
			scheduled = append(scheduled, session)
			if session.PrepCourseID != nil {
				prep = append(prep, session)
			}
		case models.SessionEnded:
			if session.FollowUpAssignmentID != nil {
				followUp = append(followUp, session)
			}
		}
	}

	utils.SendOkResponse(w, map[string]interface{}{
		"live":      live,
		"scheduled": scheduled,
		"prep":      prep,
		"followUp":  followUp,
	})
}
