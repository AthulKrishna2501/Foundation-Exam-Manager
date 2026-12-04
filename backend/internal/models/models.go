package models

import "time"

const (
	RoleCoordinator = "STUDENT_COORDINATOR"
	RoleAdmin       = "ADMIN"

	StatusPending  = "PENDING"
	StatusApproved = "APPROVED"
	StatusRejected = "REJECTED"
)

type Batch struct {
	ID        string    `json:"id"`
	BatchName string    `json:"batch_name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type UserProfile struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	Email                 string     `json:"email"`
	Phone                 string     `json:"phone"`
	BatchID               *string    `json:"batch_id"`
	BatchName             string     `json:"batch_name"`
	Role                  string     `json:"role"`
	Status                string     `json:"status"`
	IsExistingCoordinator bool       `json:"is_existing_coordinator"`
	RejectionReason       string     `json:"rejection_reason"`
	ReviewedAt            *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
}

type CoordinatorSummary struct {
	ID                    string     `json:"id"`
	ApplicationID         string     `json:"application_id"`
	Name                  string     `json:"name"`
	Email                 string     `json:"email"`
	Phone                 string     `json:"phone"`
	BatchID               *string    `json:"batch_id"`
	BatchName             string     `json:"batch_name"`
	IsExistingCoordinator bool       `json:"is_existing_coordinator"`
	RegistrationType      string     `json:"registration_type"`
	Status                string     `json:"status"`
	RejectionReason       string     `json:"rejection_reason"`
	OnHold                bool       `json:"on_hold"`
	HoldReason            string     `json:"hold_reason"`
	ReviewedByName        string     `json:"reviewed_by_name,omitempty"`
	ReviewedAt            *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
}

type Notification struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type ActivityLog struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminOverview struct {
	TotalCoordinators int `json:"total_coordinators"`
	Approved          int `json:"approved"`
	Pending           int `json:"pending"`
	Rejected          int `json:"rejected"`
	OnHold            int `json:"on_hold"`
	TotalExams        int `json:"total_exams"`
	ActiveExams       int `json:"active_exams"`
	SharedExams       int `json:"shared_exams"`
}

type Exam struct {
	ID             string    `json:"id"`
	BatchID        *string   `json:"batch_id"`
	BatchName      string    `json:"batch_name"`
	ExamType       string    `json:"exam_type"`
	ExamDate       string    `json:"exam_date"`
	SheetName      string    `json:"sheet_name"`
	TargetCount    int       `json:"target_count"`
	SelectedCount  int       `json:"selected_count"`
	SpreadsheetURL string    `json:"spreadsheet_url"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type ExamCoordinator struct {
	ID                string     `json:"id"`
	ExamID            string     `json:"exam_id"`
	UserID            string     `json:"user_id"`
	Name              string     `json:"name"`
	Email             string     `json:"email"`
	BatchName         string     `json:"batch_name"`
	RSVPStatus        string     `json:"rsvp_status"`
	SlotOrder         int        `json:"slot_order"`
	AccessGranted     bool       `json:"access_granted"`
	GrantedAt         *time.Time `json:"granted_at,omitempty"`
	QuestionSetName   string     `json:"question_set_name,omitempty"`
	ExamsTaken        int        `json:"exams_taken"`
	StudentsAssigned  int        `json:"students_assigned"`
	StudentsCompleted int        `json:"students_completed"`
}

type CoordinatorExamRequest struct {
	ID          string `json:"id"`
	BatchName   string `json:"batch_name"`
	ExamType    string `json:"exam_type"`
	ExamDate    string `json:"exam_date"`
	SheetName   string `json:"sheet_name"`
	TargetCount int    `json:"target_count"`
	FilledCount int    `json:"filled_count"`
	Status      string `json:"status"`
	MyStatus    string `json:"my_status"`
	MySlotOrder int    `json:"my_slot_order"`
}

type StudentReview struct {
	ID               string     `json:"id"`
	ExamID           string     `json:"exam_id"`
	ExamName         string     `json:"exam_name"`
	ExamDate         string     `json:"exam_date"`
	CoordinatorID    string     `json:"coordinator_id"`
	CoordinatorName  string     `json:"coordinator_name"`
	CoordinatorEmail string     `json:"coordinator_email"`
	StudentName      string     `json:"student_name"`
	BatchName        string     `json:"batch_name"`
	MeetLink         string     `json:"meet_link"`
	TheoryScore        *int       `json:"theory_score"`
	PracticalScore     *int       `json:"practical_score"`
	PracticalStartTime string     `json:"practical_start_time"`
	PracticalEndTime   string     `json:"practical_end_time"`
	RecordingLink      string     `json:"recording_link"`
	Result             string     `json:"result"`
	QuestionsAsked   string     `json:"questions_asked"`
	Feedback         string     `json:"feedback"`
	Status           string     `json:"status"`
	EvaluatedAt      *time.Time `json:"evaluated_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type QuestionSet struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Questions []string  `json:"questions"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CoordinatorQuestionSet struct {
	ExamID          string   `json:"exam_id"`
	ExamName        string   `json:"exam_name"`
	ExamDate        string   `json:"exam_date"`
	ExamStatus      string   `json:"exam_status"`
	SpreadsheetURL  string   `json:"spreadsheet_url"`
	QuestionSetID   string   `json:"question_set_id"`
	QuestionSetName string   `json:"question_set_name"`
	Questions       []string `json:"questions"`
}

type LiveExamCoordinatorProgress struct {
	CoordinatorID     string `json:"coordinator_id"`
	CoordinatorName   string `json:"coordinator_name"`
	CoordinatorEmail  string `json:"coordinator_email"`
	QuestionSetName   string `json:"question_set_name"`
	MeetLink          string `json:"meet_link"`
	AssignedStudents  int    `json:"assigned_students"`
	CompletedStudents int    `json:"completed_students"`
	PendingStudents   int    `json:"pending_students"`
}

type LiveExamProgress struct {
	ExamID            string                        `json:"exam_id"`
	SheetName         string                        `json:"sheet_name"`
	BatchName         string                        `json:"batch_name"`
	ExamType          string                        `json:"exam_type"`
	ExamDate          string                        `json:"exam_date"`
	Status            string                        `json:"status"`
	IsToday           bool                          `json:"is_today"`
	TotalCoordinators int                           `json:"total_coordinators"`
	TotalStudents     int                           `json:"total_students"`
	CompletedStudents int                           `json:"completed_students"`
	PendingStudents   int                           `json:"pending_students"`
	MeetReadyStudents int                           `json:"meet_ready_students"`
	Coordinators      []LiveExamCoordinatorProgress `json:"coordinators"`
}
