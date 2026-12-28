package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// --- чтение: карточка поручения ---

// AssignmentDetail — карточка: все поля, доказательства, история и доступные этому пользователю действия.
type AssignmentDetail struct {
	AssignmentView
	CreatedBy   string           `json:"createdBy"`
	AcceptedAt  string           `json:"acceptedAt,omitempty"`  // RFC 3339, время Душанбе
	SubmittedAt string           `json:"submittedAt,omitempty"` // последняя сдача
	CompletedAt string           `json:"completedAt,omitempty"`
	ArchivedBy  string           `json:"archivedBy,omitempty"`
	Submissions []SubmissionView `json:"submissions"`
	History     []EventView      `json:"history"`
	Allowed     []domain.Command `json:"allowed"`
}

type Submission struct {
	ID          int
	Note        string
	FileName    string
	FileKey     string
	FileSize    int64
	SubmittedBy string
	CreatedAt   time.Time
}

type SubmissionView struct {
	ID          int    `json:"id"`
	Note        string `json:"note"`
	FileName    string `json:"fileName,omitempty"`
	FileSize    int64  `json:"fileSize,omitempty"`
	SubmittedBy string `json:"submittedBy"`
	CreatedAt   string `json:"createdAt"`
}

type Event struct {
	ID      int
	Action  string
	Actor   string
	Details map[string]any
	At      time.Time
}

type EventView struct {
	ID      int            `json:"id"`
	Action  string         `json:"action"` // order_created, order_returned…
	Actor   string         `json:"actor"`
	Details map[string]any `json:"details"`
	At      string         `json:"at"`
}

// --- справочники для формы «Новое поручение» ---

type Person struct {
	ID         int    `json:"id"`
	FullName   string `json:"fullName"`
	Department string `json:"department,omitempty"`
	// Disabled — учётная запись отключена: в списках для фильтров остаётся (старые поручения), выбрать в форме нельзя.
	Disabled bool `json:"-"`
}

// ListFilters — из чего выбирать в фильтрах списков: ответственные, отделы и проекты (названия).
type ListFilters struct {
	Assignees   []Person `json:"assignees"`
	Departments []string `json:"departments"`
	Projects    []string `json:"projects"`
}

type AssignmentOptions struct {
	Today     string   `json:"today"` // ГГГГ-ММ-ДД, «сегодня» по Душанбе: раньше срок ставить нельзя
	Executors []Person `json:"executors"`
	Chiefs    []Person `json:"chiefs"`
	// Projects — проекты для необязательного поля «Проект».
	Projects []ProjectChoice `json:"projects"`
}

// ProjectChoice — проект в списке выбора.
type ProjectChoice struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// --- запись ---

// NewEvent — запись в журнал. Журнал только дополняется.
type NewEvent struct {
	Action  string
	ActorID int
	Details map[string]any
	At      time.Time
}

type StoredFile struct {
	Name string // как назвал пользователь, для показа
	Key  string // имя в хранилище
	Size int64
}

type NewSubmission struct {
	Note        string
	File        *StoredFile
	SubmittedBy int
	At          time.Time
}

// Change — что записать в поручение одной транзакцией. Пустые поля не меняются.
type Change struct {
	Status      *domain.Status
	Progress    *int
	DueOn       *time.Time
	AcceptedAt  *time.Time
	SubmittedAt *time.Time
	CompletedAt *time.Time
	// Архив: ArchivedAt и ArchivedBy ставят отметку, Unarchive снимает её.
	ArchivedAt *time.Time
	ArchivedBy *int
	Unarchive  bool
	// Проект: SetProject говорит, что связь меняется; ProjectID nil — снять проект.
	SetProject bool
	ProjectID  *int
	Submission *NewSubmission
	Events     []NewEvent
	At         time.Time // updated_at
}

// CreatedAssignment — что вернуло создание: номер нужен окну для сообщения «Поручение … создано».
type CreatedAssignment struct {
	ID     int
	Number string
}

type NewAssignment struct {
	Title      string
	GivenByID  int
	CreatedBy  int
	AssigneeID int
	GivenOn    time.Time
	DueOn      time.Time
	ProjectID  *int       // необязательно: сразу привязать к проекту
	Events     []NewEvent // сразу после вставки; EntityID подставит репозиторий
	At         time.Time
}
