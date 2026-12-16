// Package seed создаёт вымышленные демо-данные по теме связи.
// Все даты считаются от дня запуска, поэтому в любой день демо есть и просроченные, и свежие поручения.
package seed

import (
	"fmt"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
)

type Actor int

const (
	ActorChief Actor = iota
	ActorAssistant
	ActorAssignee // исполнитель поручения
)

type UserPlan struct {
	Login, FullName, Role string
	Dept                  int // индекс в Plan.Departments, -1 если отдела нет
}

type EventPlan struct {
	Actor   Actor
	Action  string
	At      time.Time
	Details map[string]any
}

type SubmissionPlan struct {
	Note string
	At   time.Time
}

type AssignmentPlan struct {
	Number, Title                        string
	Dept                                 int
	Status                               domain.Status
	Progress                             int
	GivenOn, DueOn                       time.Time
	AcceptedAt, SubmittedAt, CompletedAt *time.Time
	Submissions                          []SubmissionPlan
	Events                               []EventPlan
}

type Plan struct {
	Departments []string
	Users       []UserPlan
	Assignments []AssignmentPlan
}

var departments = []string{
	"Отдел обслуживания сетей",             // 0
	"Отдел контроля качества сигнала",      // 1
	"Отдел работы с обращениями абонентов", // 2
	"Отдел отчётности и аналитики",         // 3
	"Юридический отдел",                    // 4
	"Отдел цифрового развития",             // 5
}

// Имена вымышленные, совпадения с реальными людьми случайны.
var users = []UserPlan{
	{"chief", "Фируз Рахимов", "chief", -1},
	{"assistant", "Нигина Саидова", "assistant", -1},
	{"head_network", "Шохрух Мирзоев", "executor", 0},
	{"head_signal", "Зарина Каримова", "executor", 1},
	{"head_appeals", "Манижа Абдуллоева", "executor", 2},
	{"head_reports", "Бахтиёр Холов", "executor", 3},
	{"head_legal", "Саидахмад Назаров", "executor", 4},
	{"head_digital", "Умеда Шарипова", "executor", 5},
}

var submitNotes = []string{
	"Работа выполнена. Акт приёмки и фотографии лежат в общей папке.",
	"Отчёт подготовлен, таблицы и выводы находятся в общем документе.",
	"Результаты проверки зафиксированы, список замечаний устранён.",
}

var returnReasons = []string{
	"Нужен подписанный акт, доказательств недостаточно.",
	"Цифры не совпадают с отчётом, пожалуйста, перепроверьте.",
}

var postponeReasons = []string{
	"Задержка поставки необходимых материалов.",
	"Согласование с компанией-партнёром затянулось.",
}

// assignmentSpec — описание поручения в днях от сегодняшнего дня (T).
type assignmentSpec struct {
	dept      int
	title     string
	status    domain.Status
	progress  int
	givenAgo  int  // выдано T-givenAgo
	dueIn     int  // срок T+dueIn (отрицательное — срок уже прошёл)
	submitAgo int  // для in_review/done: последняя сдача T-submitAgo
	returned  bool // до последней сдачи работу уже возвращали на доработку
	postponed bool // срок переносили (был на неделю раньше)
}

const (
	new_ = domain.StatusNew
	inp  = domain.StatusInProgress
	rev  = domain.StatusInReview
	done = domain.StatusDone
)

var specs = []assignmentSpec{
	// Отдел обслуживания сетей
	{0, "Профилактическое обслуживание опор базовых станций", inp, 60, 12, 9, 0, false, false},
	{0, "Замена волоконно-оптических кабелей на магистральной линии", inp, 35, 20, -3, 0, false, true},
	{0, "Проверка резервного электропитания на узлах связи", done, 100, 30, -10, 12, false, false},
	{0, "Подготовка плана ремонта кабельных линий на 2027 год", new_, 0, 1, 20, 0, false, false},
	// Отдел контроля качества сигнала
	{1, "Проверка качества сигнала на центральных улицах города", rev, 95, 15, 2, 1, false, false},
	{1, "Замеры уровня сигнала 4G в отдалённых районах", inp, 20, 10, -2, 0, false, false},
	{1, "Отчёт по проверке сигнала за третий квартал", done, 100, 60, -45, 47, false, false},
	{1, "Карта качества сигнала на 2027 год", new_, 0, 0, 25, 0, false, false},
	// Отдел работы с обращениями абонентов
	{2, "Рассмотрение обращений абонентов об отсутствии связи", inp, 70, 8, 4, 0, false, false},
	{2, "Сокращение срока ответа на обращения до 3 дней", rev, 90, 25, -1, 1, true, false},
	{2, "Обновление шаблонов ответов на повторные обращения", done, 100, 40, -20, 22, false, false},
	{2, "Анализ ночных жалоб абонентов", new_, 0, 14, -1, 0, false, false},
	// Отдел отчётности и аналитики
	{3, "Квартальный отчёт о деятельности Службы", inp, 75, 10, 8, 0, false, false},
	{3, "Ежемесячный отчёт о качестве обслуживания", rev, 98, 9, 3, 1, false, false},
	{3, "Сводка годовых показателей за 2026 год", inp, 15, 5, 17, 0, false, false},
	{3, "Отчёт об использовании ремонтного бюджета", done, 100, 35, -15, 16, true, false},
	// Юридический отдел
	{4, "Договор на услуги с компанией-партнёром", inp, 85, 32, -11, 0, false, true},
	{4, "Рассмотрение договора аренды площадок под базовые станции", inp, 40, 6, 10, 0, false, false},
	{4, "Согласование изменений в договор поставки", rev, 80, 18, -4, 2, false, false},
	{4, "Юридическая проверка внутреннего положения", new_, 0, 1, 14, 0, false, false},
	// Отдел цифрового развития
	{5, "Обновление сайта", inp, 40, 17, 4, 0, false, false},
	{5, "Добавление на сайт раздела онлайн-обращений", new_, 0, 2, 12, 0, false, false},
	{5, "Проверка безопасности официального сайта", done, 100, 28, -8, 9, false, false},
	{5, "Подготовка руководства пользователя для дашборда руководителя", inp, 25, 4, 6, 0, false, false},
}

// Build собирает данные относительно now. Чистая функция: ничего не пишет в БД.
func Build(now time.Time) Plan {
	today := clock.Today(clock.Fixed(now))
	capNow := func(t time.Time) time.Time {
		if t.After(now) {
			return now
		}
		return t
	}
	at := func(daysFromToday, hour int) time.Time {
		return capNow(clock.At(clock.AddDays(today, daysFromToday), hour))
	}

	p := Plan{Departments: departments, Users: users}
	for i, s := range specs {
		given := clock.AddDays(today, -s.givenAgo)
		due := clock.AddDays(today, s.dueIn)
		o := AssignmentPlan{
			Number:   fmt.Sprintf("ДМ-%03d", i+1), // «ДМ» — демо; настоящие номера будут ПР-год-№
			Title:    s.title,
			Dept:     s.dept,
			Status:   s.status,
			Progress: s.progress,
			GivenOn:  given,
			DueOn:    due,
		}
		ev := func(a Actor, action string, t time.Time, d map[string]any) {
			if d == nil {
				d = map[string]any{}
			}
			o.Events = append(o.Events, EventPlan{a, action, t, d})
		}

		ev(ActorAssistant, domain.ActionAssignmentCreated, at(-s.givenAgo, 9), nil)
		if s.postponed {
			ev(ActorAssistant, domain.ActionAssignmentDeadlineChanged, at(-s.givenAgo+3, 11), map[string]any{
				"from":   clock.AddDays(due, -7).Format("2006-01-02"),
				"to":     due.Format("2006-01-02"),
				"reason": postponeReasons[i%len(postponeReasons)],
			})
		}
		if s.status != domain.StatusNew {
			t := at(-s.givenAgo+1, 10)
			o.AcceptedAt = &t
			ev(ActorAssignee, domain.ActionAssignmentAccepted, t, nil)
		}

		submit := func(day int, hour int) {
			note := submitNotes[(i+len(o.Submissions))%len(submitNotes)]
			t := at(day, hour)
			o.Submissions = append(o.Submissions, SubmissionPlan{Note: note, At: t})
			ev(ActorAssignee, domain.ActionAssignmentSubmitted, t, nil)
			o.SubmittedAt = &t
		}
		if s.returned {
			submit(-s.givenAgo+3, 15)
			ev(ActorChief, domain.ActionAssignmentReturned, at(-s.givenAgo+4, 11), map[string]any{
				"reason": returnReasons[i%len(returnReasons)],
			})
		}

		switch s.status {
		case domain.StatusInProgress:
			ev(ActorAssignee, domain.ActionAssignmentProgressChanged, at(-1, 16), map[string]any{"from": 0, "to": s.progress})
		case domain.StatusInReview:
			ev(ActorAssignee, domain.ActionAssignmentProgressChanged, at(-s.submitAgo, 9), map[string]any{"from": 0, "to": s.progress})
			submit(-s.submitAgo, 14)
		case domain.StatusDone:
			submit(-s.submitAgo, 14)
			t := at(-s.submitAgo+1, 11)
			o.CompletedAt = &t
			ev(ActorChief, domain.ActionAssignmentApproved, t, nil)
		}
		p.Assignments = append(p.Assignments, o)
	}
	return p
}
