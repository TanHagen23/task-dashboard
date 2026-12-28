package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/filestore"
	"taskdashboard/internal/models"
)

type assignmentRepo interface {
	All(ctx context.Context) ([]models.Assignment, error) // без архивных
	ByAssignee(ctx context.Context, userID int) ([]models.Assignment, error)
	Archived(ctx context.Context) ([]models.Assignment, error)
	ByID(ctx context.Context, id int) (models.Assignment, error)
	Submissions(ctx context.Context, id int) ([]models.Submission, error)
	Submission(ctx context.Context, id, submissionID int) (models.Submission, error)
	History(ctx context.Context, id int) ([]models.Event, error)
	Executors(ctx context.Context) ([]models.Person, error)
	Chiefs(ctx context.Context) ([]models.Person, error)
	Departments(ctx context.Context) ([]models.Department, error)
	Apply(ctx context.Context, id int, decide func(models.Assignment) (models.Change, error)) error
	Create(ctx context.Context, year int, in models.NewAssignment) (models.CreatedAssignment, error)
	ProjectByID(ctx context.Context, id int) (models.Project, error)
	Projects(ctx context.Context) ([]models.Project, error)
}

type fileStore interface {
	Save(r io.Reader, max int64) (key string, size int64, err error)
	Open(key string) (io.ReadCloser, error)
	Delete(key string)
}

type AssignmentService struct {
	repo  assignmentRepo
	files fileStore
	clock clock.Clock
}

func NewAssignmentService(repo assignmentRepo, files fileStore, clk clock.Clock) *AssignmentService {
	return &AssignmentService{repo: repo, files: files, clock: clk}
}

const (
	maxTitleRunes  = 300
	maxNoteRunes   = 5000
	maxReasonRunes = 1000
	maxNameRunes   = 150

	// MaxFileSize — предел файла-доказательства.
	MaxFileSize = 10 << 20
)

// --- чтение ---

// All — все поручения, кроме архивных (начальник Службы и помощник), отобранные по фильтру q.
func (s *AssignmentService) All(ctx context.Context, actor models.User, q ListQuery) ([]models.AssignmentListItem, error) {
	if actor.Role == domain.RoleExecutor {
		return nil, models.ErrForbidden
	}
	f, err := newListFilter(q)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.All(ctx)
	if err != nil {
		return nil, err
	}
	return s.items(actor, f.narrow(list, clock.Today(s.clock))), nil
}

// Mine — только поручения этого исполнителя, кроме архивных, по фильтру q. Чужие недоступны и через фильтр:
// список строится по пользователю из сессии, а условия только сужают его.
func (s *AssignmentService) Mine(ctx context.Context, actor models.User, q ListQuery) ([]models.AssignmentListItem, error) {
	f, err := newListFilter(q)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ByAssignee(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	return s.items(actor, f.narrow(list, clock.Today(s.clock))), nil
}

// Archived — архив (начальник Службы и помощник), по фильтру q.
func (s *AssignmentService) Archived(ctx context.Context, actor models.User, q ListQuery) ([]models.AssignmentListItem, error) {
	if actor.Role == domain.RoleExecutor {
		return nil, models.ErrForbidden
	}
	f, err := newListFilter(q)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.Archived(ctx)
	if err != nil {
		return nil, err
	}
	return s.items(actor, f.narrow(list, clock.Today(s.clock))), nil
}

// items — строки списка с действиями, доступными этому пользователю.
func (s *AssignmentService) items(actor models.User, list []models.Assignment) []models.AssignmentListItem {
	today := clock.Today(s.clock)
	out := make([]models.AssignmentListItem, 0, len(list)) // в JSON пустой список это [], а не null
	for _, a := range list {
		out = append(out, models.AssignmentListItem{AssignmentView: viewOf(a, today), Allowed: allowed(actor, a)})
	}
	return out
}

func allowed(actor models.User, a models.Assignment) []domain.Command {
	return domain.Available(actor.Role, a.AssigneeID == actor.ID, a.Status, a.ArchivedAt != nil)
}

func assignmentViews(list []models.Assignment, today time.Time) []models.AssignmentView {
	out := make([]models.AssignmentView, 0, len(list)) // в JSON пустой список это [], а не null
	for _, a := range list {
		out = append(out, viewOf(a, today))
	}
	return out
}

func viewOf(a models.Assignment, today time.Time) models.AssignmentView {
	var deadline *domain.Deadline
	if d, ok := domain.DeadlineOf(a.Status, a.DueOn, today); ok {
		deadline = &d
	}
	return models.AssignmentView{
		Deadline:        deadline,
		ID:              a.ID,
		Number:          a.Number,
		Title:           a.Title,
		GivenBy:         a.GivenBy,
		Assignee:        a.Assignee,
		Department:      a.Department,
		GivenOn:         a.GivenOn.Format(time.DateOnly),
		DueOn:           a.DueOn.Format(time.DateOnly),
		Status:          a.Status,
		Bucket:          domain.BucketOf(a.Status, a.DueOn, today),
		Overdue:         domain.IsOverdue(a.Status, a.DueOn, today),
		Progress:        a.Progress,
		DeadlineChanges: a.DeadlineChanges,
		Evidence:        a.Evidence,
		ArchivedAt:      stamp(a.ArchivedAt),
		Project:         a.Project,
		ProjectID:       a.ProjectID,
	}
}

// visible: исполнитель видит только свои поручения; чужое для него «не найдено».
func visible(actor models.User, a models.Assignment) bool {
	return actor.Role != domain.RoleExecutor || a.AssigneeID == actor.ID
}

// Detail — карточка: поля, доказательства, история и то, что этот пользователь может сделать сейчас.
func (s *AssignmentService) Detail(ctx context.Context, actor models.User, id int) (models.AssignmentDetail, error) {
	a, err := s.repo.ByID(ctx, id)
	if err != nil {
		return models.AssignmentDetail{}, err
	}
	if !visible(actor, a) {
		return models.AssignmentDetail{}, models.ErrNotFound
	}
	subs, err := s.repo.Submissions(ctx, id)
	if err != nil {
		return models.AssignmentDetail{}, err
	}
	history, err := s.repo.History(ctx, id)
	if err != nil {
		return models.AssignmentDetail{}, err
	}

	d := models.AssignmentDetail{
		AssignmentView: viewOf(a, clock.Today(s.clock)),
		CreatedBy:      a.CreatedBy,
		AcceptedAt:     stamp(a.AcceptedAt),
		SubmittedAt:    stamp(a.SubmittedAt),
		CompletedAt:    stamp(a.CompletedAt),
		ArchivedBy:     a.ArchivedBy,
		Submissions:    make([]models.SubmissionView, 0, len(subs)),
		History:        make([]models.EventView, 0, len(history)),
		Allowed:        allowed(actor, a),
	}
	for _, sub := range subs {
		d.Submissions = append(d.Submissions, models.SubmissionView{
			ID: sub.ID, Note: sub.Note, FileName: sub.FileName, FileSize: sub.FileSize,
			SubmittedBy: sub.SubmittedBy, CreatedAt: stampTime(sub.CreatedAt),
		})
	}
	for _, e := range history {
		if e.Details == nil {
			e.Details = map[string]any{}
		}
		d.History = append(d.History, models.EventView{ID: e.ID, Action: e.Action, Actor: e.Actor, Details: e.Details, At: stampTime(e.At)})
	}
	return d, nil
}

func stampTime(t time.Time) string { return t.In(clock.Location()).Format(time.RFC3339) }

func stamp(t *time.Time) string {
	if t == nil {
		return ""
	}
	return stampTime(*t)
}

// Options — справочники для формы «Новое поручение».
func (s *AssignmentService) Options(ctx context.Context, actor models.User) (models.AssignmentOptions, error) {
	if !domain.RoleMay(domain.CommandCreate, actor.Role) {
		return models.AssignmentOptions{}, models.ErrForbidden
	}
	executors, err := s.repo.Executors(ctx)
	if err != nil {
		return models.AssignmentOptions{}, err
	}
	chiefs, err := s.repo.Chiefs(ctx)
	if err != nil {
		return models.AssignmentOptions{}, err
	}
	executors, chiefs = activePeople(executors), activePeople(chiefs) // отключённым поручение не дают
	projects, err := s.repo.Projects(ctx)
	if err != nil {
		return models.AssignmentOptions{}, err
	}
	return models.AssignmentOptions{
		Today:     clock.Today(s.clock).Format(time.DateOnly),
		Executors: executors,
		Chiefs:    chiefs,
		Projects:  projectChoices(projects),
	}, nil
}

// --- запись ---

type CreateInput struct {
	Title      string
	AssigneeID int
	GivenByID  int
	DueOn      string // ГГГГ-ММ-ДД
	ProjectID  *int   // необязательно; nil — без проекта
}

// Create заводит поручение: номер, статус «Новое» и 0% проставляются здесь и в БД, а не приходят от клиента.
func (s *AssignmentService) Create(ctx context.Context, actor models.User, in CreateInput) (models.CreatedAssignment, error) {
	if !domain.RoleMay(domain.CommandCreate, actor.Role) {
		return models.CreatedAssignment{}, models.ErrForbidden
	}
	title, err := required(in.Title, maxTitleRunes, models.ErrTitleRequired, models.ErrTitleTooLong)
	if err != nil {
		return models.CreatedAssignment{}, err
	}
	now := s.clock.Now()
	today := clock.Today(s.clock)
	due, err := parseDay(in.DueOn)
	if err != nil {
		return models.CreatedAssignment{}, err
	}
	if due.Before(today) {
		return models.CreatedAssignment{}, models.ErrDueInPast
	}
	executors, err := s.repo.Executors(ctx)
	if err != nil {
		return models.CreatedAssignment{}, err
	}
	if !hasPerson(activePeople(executors), in.AssigneeID) {
		return models.CreatedAssignment{}, models.ErrAssigneeInvalid
	}
	chiefs, err := s.repo.Chiefs(ctx)
	if err != nil {
		return models.CreatedAssignment{}, err
	}
	if !hasPerson(activePeople(chiefs), in.GivenByID) {
		return models.CreatedAssignment{}, models.ErrGivenByInvalid
	}

	created := models.NewEvent{Action: domain.ActionAssignmentCreated, ActorID: actor.ID, At: now}
	if in.ProjectID != nil {
		project, err := s.repo.ProjectByID(ctx, *in.ProjectID)
		if errors.Is(err, models.ErrNotFound) {
			return models.CreatedAssignment{}, models.ErrProjectInvalid
		}
		if err != nil {
			return models.CreatedAssignment{}, err
		}
		created.Details = map[string]any{"project": project.Name} // в истории: «создано в проекте…»
	}

	return s.repo.Create(ctx, today.Year(), models.NewAssignment{
		Title:      title,
		GivenByID:  in.GivenByID,
		CreatedBy:  actor.ID,
		AssigneeID: in.AssigneeID,
		GivenOn:    today,
		DueOn:      due,
		ProjectID:  in.ProjectID,
		At:         now,
		Events:     []models.NewEvent{created},
	})
}

// Accept — «Принято»: новое → в работе.
func (s *AssignmentService) Accept(ctx context.Context, actor models.User, id int) error {
	return s.command(ctx, actor, domain.CommandAccept, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		next, _ := domain.NextStatus(domain.CommandAccept)
		return models.Change{
			Status: &next, AcceptedAt: &now, At: now,
			Events: []models.NewEvent{{Action: domain.ActionAssignmentAccepted, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// SetProgress — «Обновить прогресс»: только принятое поручение, не больше 99%.
func (s *AssignmentService) SetProgress(ctx context.Context, actor models.User, id, progress int) error {
	if !domain.RoleMay(domain.CommandProgress, actor.Role) {
		return models.ErrForbidden
	}
	if !domain.ValidProgress(progress) {
		return models.ErrProgressRange
	}
	return s.command(ctx, actor, domain.CommandProgress, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		if progress == cur.Progress {
			return models.Change{}, models.ErrProgressUnchanged
		}
		return models.Change{
			Progress: &progress, At: now,
			Events: []models.NewEvent{{
				Action: domain.ActionAssignmentProgressChanged, ActorID: actor.ID, At: now,
				Details: map[string]any{"from": cur.Progress, "to": progress},
			}},
		}, nil
	})
}

// Upload — файл, приложенный к сдаче.
type Upload struct {
	Name string
	Body io.Reader
}

type SubmitInput struct {
	Note string
	File *Upload // по желанию
}

// Submit — «Сдать на проверку»: нужен текст-доказательство. Из «Новое» принятие подразумевается.
func (s *AssignmentService) Submit(ctx context.Context, actor models.User, id int, in SubmitInput) error {
	if !domain.RoleMay(domain.CommandSubmit, actor.Role) {
		return models.ErrForbidden
	}
	note, err := required(in.Note, maxNoteRunes, models.ErrNoteRequired, models.ErrNoteTooLong)
	if err != nil {
		return err
	}
	var name string
	var body io.Reader
	if in.File != nil {
		if name, err = fileName(in.File.Name); err != nil {
			return err
		}
		if body, err = checkContent(strings.ToLower(path.Ext(name)), in.File.Body); err != nil {
			return err
		}
	}

	// сначала файл на диск, потом запись в БД; если БД откажет, файл убираем
	var stored *models.StoredFile
	if in.File != nil {
		key, size, err := s.files.Save(body, MaxFileSize)
		if errors.Is(err, filestore.ErrTooLarge) {
			return models.ErrFileTooLarge
		}
		if err != nil {
			return err
		}
		stored = &models.StoredFile{Name: name, Key: key, Size: size}
	}
	err = s.command(ctx, actor, domain.CommandSubmit, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		next, _ := domain.NextStatus(domain.CommandSubmit)
		ch := models.Change{
			Status: &next, SubmittedAt: &now, At: now,
			Submission: &models.NewSubmission{Note: note, File: stored, SubmittedBy: actor.ID, At: now},
		}
		if cur.Status == domain.StatusNew {
			ch.AcceptedAt = &now // в БД «не новое» требует даты принятия
			ch.Events = append(ch.Events, models.NewEvent{
				Action: domain.ActionAssignmentAccepted, ActorID: actor.ID, At: now, Details: map[string]any{"implicit": true},
			})
		}
		details := map[string]any{}
		if stored != nil {
			details["file"] = stored.Name
		}
		ch.Events = append(ch.Events, models.NewEvent{Action: domain.ActionAssignmentSubmitted, ActorID: actor.ID, At: now, Details: details})
		return ch, nil
	})
	if err != nil && stored != nil {
		s.files.Delete(stored.Key)
	}
	return err
}

// Approve — «Подтвердить исполнение»: на проверке → исполнено, 100%.
func (s *AssignmentService) Approve(ctx context.Context, actor models.User, id int) error {
	return s.command(ctx, actor, domain.CommandApprove, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		next, _ := domain.NextStatus(domain.CommandApprove)
		full := 100
		return models.Change{
			Status: &next, Progress: &full, CompletedAt: &now, At: now,
			Events: []models.NewEvent{{Action: domain.ActionAssignmentApproved, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// Return — «Вернуть на доработку»: на проверке → в работе, причина обязательна.
func (s *AssignmentService) Return(ctx context.Context, actor models.User, id int, reason string) error {
	if !domain.RoleMay(domain.CommandReturn, actor.Role) {
		return models.ErrForbidden
	}
	reason, err := required(reason, maxReasonRunes, models.ErrReasonRequired, models.ErrReasonTooLong)
	if err != nil {
		return err
	}
	return s.command(ctx, actor, domain.CommandReturn, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		next, _ := domain.NextStatus(domain.CommandReturn)
		return models.Change{
			Status: &next, At: now,
			Events: []models.NewEvent{{
				Action: domain.ActionAssignmentReturned, ActorID: actor.ID, At: now, Details: map[string]any{"reason": reason},
			}},
		}, nil
	})
}

// Postpone — «Перенести срок»: причина обязательна, прежний срок остаётся в журнале.
func (s *AssignmentService) Postpone(ctx context.Context, actor models.User, id int, dueOn, reason string) error {
	if !domain.RoleMay(domain.CommandPostpone, actor.Role) {
		return models.ErrForbidden
	}
	reason, err := required(reason, maxReasonRunes, models.ErrReasonRequired, models.ErrReasonTooLong)
	if err != nil {
		return err
	}
	due, err := parseDay(dueOn)
	if err != nil {
		return err
	}
	if due.Before(clock.Today(s.clock)) {
		return models.ErrDueInPast
	}
	return s.command(ctx, actor, domain.CommandPostpone, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		if due.Equal(cur.DueOn) {
			return models.Change{}, models.ErrDueUnchanged
		}
		return models.Change{
			DueOn: &due, At: now,
			Events: []models.NewEvent{{
				Action: domain.ActionAssignmentDeadlineChanged, ActorID: actor.ID, At: now,
				Details: map[string]any{"from": cur.DueOn.Format(time.DateOnly), "to": due.Format(time.DateOnly), "reason": reason},
			}},
		}, nil
	})
}

// SetProject — «Сменить проект»: привязывает поручение к проекту или снимает проект (projectID nil).
// Изменение пишется в журнал: из какого проекта в какой (пусто — «без проекта»). Архивное поручение не меняется.
func (s *AssignmentService) SetProject(ctx context.Context, actor models.User, id int, projectID *int) error {
	if !domain.RoleMay(domain.CommandProject, actor.Role) {
		return models.ErrForbidden
	}
	var name string
	if projectID != nil {
		p, err := s.repo.ProjectByID(ctx, *projectID)
		if errors.Is(err, models.ErrNotFound) {
			return models.ErrProjectInvalid
		}
		if err != nil {
			return err
		}
		name = p.Name
	}
	return s.command(ctx, actor, domain.CommandProject, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		if projectID == nil && cur.ProjectID == 0 && cur.Project == "" || projectID != nil && cur.ProjectID == *projectID {
			return models.Change{}, models.ErrProjectSame
		}
		return models.Change{
			SetProject: true, ProjectID: projectID, At: now,
			Events: []models.NewEvent{{
				Action: domain.ActionAssignmentProjectChanged, ActorID: actor.ID, At: now,
				Details: map[string]any{"from": cur.Project, "to": name},
			}},
		}, nil
	})
}

// Archive — «В архив»: только исполненное. Поручение не удаляется и номер за ним остаётся.
func (s *AssignmentService) Archive(ctx context.Context, actor models.User, id int) error {
	return s.command(ctx, actor, domain.CommandArchive, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		return models.Change{
			ArchivedAt: &now, ArchivedBy: &actor.ID, At: now,
			Events: []models.NewEvent{{Action: domain.ActionAssignmentArchived, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// Unarchive — «Вернуть из архива»: поручение снова в списках и на дашборде.
func (s *AssignmentService) Unarchive(ctx context.Context, actor models.User, id int) error {
	return s.command(ctx, actor, domain.CommandUnarchive, id, func(cur models.Assignment, now time.Time) (models.Change, error) {
		return models.Change{
			Unarchive: true, At: now,
			Events: []models.NewEvent{{Action: domain.ActionAssignmentUnarchived, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// command — общая часть всех действий над поручением: роль, «своё ли поручение», архив, допустимость в статусе.
// Всё это проверяется внутри транзакции, под блокировкой строки.
func (s *AssignmentService) command(ctx context.Context, actor models.User, cmd domain.Command, id int,
	build func(cur models.Assignment, now time.Time) (models.Change, error)) error {
	if !domain.RoleMay(cmd, actor.Role) {
		return models.ErrForbidden
	}
	now := s.clock.Now()
	return s.repo.Apply(ctx, id, func(cur models.Assignment) (models.Change, error) {
		if !visible(actor, cur) {
			return models.Change{}, models.ErrNotFound
		}
		if archived := cur.ArchivedAt != nil; !domain.ArchiveAllows(cmd, archived) {
			if archived {
				return models.Change{}, models.ErrArchived
			}
			return models.Change{}, models.ErrNotArchived
		}
		if !domain.StatusAllows(cmd, cur.Status) {
			switch {
			case cmd == domain.CommandProgress && cur.Status == domain.StatusNew:
				return models.Change{}, models.ErrAcceptFirst
			case cmd == domain.CommandArchive:
				return models.Change{}, models.ErrArchiveNotDone
			}
			return models.Change{}, models.ErrInvalidTransition
		}
		return build(cur, now)
	})
}

// File — файл сдачи для скачивания.
type File struct {
	Name string
	Size int64
	Body io.ReadCloser
}

// OpenFile отдаёт файл тому, кто видит поручение.
func (s *AssignmentService) OpenFile(ctx context.Context, actor models.User, id, submissionID int) (File, error) {
	a, err := s.repo.ByID(ctx, id)
	if err != nil {
		return File{}, err
	}
	if !visible(actor, a) {
		return File{}, models.ErrNotFound
	}
	sub, err := s.repo.Submission(ctx, id, submissionID)
	if err != nil {
		return File{}, err
	}
	if sub.FileKey == "" {
		return File{}, models.ErrNotFound
	}
	body, err := s.files.Open(sub.FileKey)
	if errors.Is(err, fs.ErrNotExist) {
		// запись о файле есть, самого файла на диске нет (например, после восстановления без папки uploads)
		log.Printf("файл доказательства %d поручения %d: нет на диске", submissionID, id)
		return File{}, models.ErrNotFound
	}
	if err != nil {
		return File{}, fmt.Errorf("открытие файла доказательства %d поручения %d: %w", submissionID, id, err)
	}
	return File{Name: sub.FileName, Size: sub.FileSize, Body: body}, nil
}

// --- проверки ввода ---

func required(v string, max int, empty, tooLong *models.RuleError) (string, error) {
	v = strings.TrimSpace(v)
	switch n := utf8.RuneCountInString(v); {
	case n == 0:
		return "", empty
	case n > max:
		return "", tooLong
	}
	return v, nil
}

func parseDay(v string) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return time.Time{}, models.ErrBadDate
	}
	return d, nil
}

func hasPerson(list []models.Person, id int) bool {
	for _, p := range list {
		if p.ID == id {
			return true
		}
	}
	return false
}

// fileName оставляет для показа только имя без пути, управляющих и невидимых символов форматирования
// и проверяет, что расширение из списка (содержимое сверяет checkContent).
// Символы категории Cf убираются, иначе U+202E развернёт имя: «акт» + U+202E + «fdp.txt» покажется как «актtxt.pdf».
func fileName(raw string) (string, error) {
	raw = strings.ReplaceAll(raw, `\`, "/")
	name := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, path.Base(raw))
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return "", models.ErrFileType
	}
	if fileKinds[strings.ToLower(path.Ext(name))] == nil {
		return "", models.ErrFileType
	}
	if r := []rune(name); len(r) > maxNameRunes {
		ext := path.Ext(name)
		name = string(r[:maxNameRunes-utf8.RuneCountInString(ext)]) + ext
	}
	return name, nil
}

// activePeople — без отключённых учётных записей: им поручение не дают и от их имени не заводят.
// В фильтрах списков и журнала отключённые остаются: их старые поручения и записи никуда не делись.
func activePeople(list []models.Person) []models.Person {
	out := make([]models.Person, 0, len(list))
	for _, p := range list {
		if !p.Disabled {
			out = append(out, p)
		}
	}
	return out
}
