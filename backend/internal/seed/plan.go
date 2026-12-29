// Package seed создаёт вымышленные демо-данные по теме связи.
// Все даты считаются от дня запуска, поэтому в любой день демо есть и просроченные, и свежие поручения.
// Набор рассчитан на новую пустую базу (см. Run).
package seed

import (
	"fmt"
	"sort"
	"strconv"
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

// ProjectPlan — проект. Статус и процент вводятся вручную, как в самом приложении.
type ProjectPlan struct {
	Name, Partner, Contract, Stage string
	ContractUntil                  time.Time // срок договора
	Dept                           int       // ответственный отдел: индекс в Plan.Departments
	Status                         string    // domain.ProjectStatuses
	Progress                       int
	StartOn, EndOn                 time.Time
	Description                    string
	CreatedAt, UpdatedAt           time.Time
	Events                         []EventPlan // история проекта: создан, затем правки (entity_type = 'project')
}

type AssignmentPlan struct {
	Number, Title                        string
	Dept                                 int
	Project                              int // индекс в Plan.Projects, -1 — без проекта
	Status                               domain.Status
	Progress                             int
	GivenOn, DueOn                       time.Time
	AcceptedAt, SubmittedAt, CompletedAt *time.Time
	ArchivedAt                           *time.Time // только у исполненных; архивирует помощник
	Submissions                          []SubmissionPlan
	Events                               []EventPlan
}

type Plan struct {
	Departments []string
	Users       []UserPlan
	Projects    []ProjectPlan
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
	{"admin", "Администратор системы", "admin", -1}, // только «Пользователи»: к поручениям доступа нет
}

// projectSpec — проект. Дни — от сегодняшнего: startAgo и createdAgo назад, endIn вперёд (отрицательное — срок прошёл),
// updatedAgo — когда обновляли последний раз. prevStatus и prevProgress — каким проект был до этого обновления:
// из них собирается запись «изменён» в истории (она есть у каждого проекта, иначе «Последнее обновление» совпало бы с датой
// создания). Пустой prevStatus — статус не менялся, в записи только процент.
type projectSpec struct {
	name, partner, contract, stage string
	contractIn                     int // срок договора: через сколько дней от сегодняшнего (после окончания проекта)
	dept                           int
	status                         string
	progress                       int
	startAgo, endIn                int
	description                    string
	createdAgo, updatedAgo         int
	prevStatus                     string
	prevProgress                   int
}

// Компании и договоры вымышленные.
var projectSpecs = []projectSpec{
	{"Модернизация магистральной сети", "ООО «Сигнал-Строй»", "Д-2026/014", "Монтаж оборудования", 120, 0, "in_work", 68, 130, 45,
		"Замена магистральных узлов и прокладка новых линий между районными центрами.", 134, 2, "", 62},
	{"Связь в горных районах", "ООО «Высота-Связь»", "Д-2026/021", "Строительство вышек", 75, 1, "at_risk", 32, 150, 20,
		"Вышки и базовые станции для посёлков, где сейчас нет устойчивой связи. Есть риск не успеть до снега.", 155, 5, "delayed", 35},
	{"Единый центр обращений", "АО «Контакт-Сервис»", "Д-2026/009", "Опытная эксплуатация", 40, 2, "on_track", 84, 200, 12,
		"Единый номер и рабочие места операторов для приёма обращений абонентов.", 205, 1, "", 78},
	{"Резервное электропитание узлов связи", "ООО «ЭнергоУзел»", "Д-2026/017", "Поставка оборудования", 25, 0, "delayed", 46, 140, -3,
		"Источники бесперебойного питания и аккумуляторы для узлов связи. Поставка оборудования отстаёт от графика.", 145, 3, "in_work", 50},
	{"Обновление сайта и онлайн-обращения", "ООО «Веб-Студия Линия»", "Д-2026/025", "Разработка", 150, 5, "delayed", 55, 90, 60,
		"Новый сайт Службы и форма онлайн-обращений абонентов.", 95, 4, "on_track", 60},
}

// story собирает историю одного поручения. Дни — от сегодняшнего (отрицательные — в прошлом),
// час — по Душанбе. Статус и процент выводятся из событий, поэтому история и поручение не расходятся.
type story struct {
	a        *AssignmentPlan
	today    time.Time
	now      time.Time
	progress int
}

func (s *story) at(day, hour int) time.Time {
	t := clock.At(clock.AddDays(s.today, day), hour)
	if t.After(s.now) {
		return s.now // в день запуска событие не может быть «из будущего»
	}
	return t
}

func (s *story) ev(actor Actor, action string, day, hour int, details map[string]any) time.Time {
	if details == nil {
		details = map[string]any{}
	}
	t := s.at(day, hour)
	s.a.Events = append(s.a.Events, EventPlan{actor, action, t, details})
	return t
}

func (s *story) created(day, hour int) {
	s.ev(ActorAssistant, domain.ActionAssignmentCreated, day, hour, nil)
}

func (s *story) accepted(day, hour int) {
	t := s.ev(ActorAssignee, domain.ActionAssignmentAccepted, day, hour, nil)
	if s.a.AcceptedAt == nil {
		s.a.AcceptedAt = &t
	}
	s.a.Status = domain.StatusInProgress
}

func (s *story) progressTo(day, hour, to int) {
	s.ev(ActorAssignee, domain.ActionAssignmentProgressChanged, day, hour, map[string]any{"from": s.progress, "to": to})
	s.progress = to
}

func (s *story) submitted(day, hour int, note string) {
	t := s.ev(ActorAssignee, domain.ActionAssignmentSubmitted, day, hour, nil)
	s.a.Submissions = append(s.a.Submissions, SubmissionPlan{Note: note, At: t})
	s.a.SubmittedAt = &t
	s.a.Status = domain.StatusInReview
}

func (s *story) returned(day, hour int, reason string) {
	s.ev(ActorChief, domain.ActionAssignmentReturned, day, hour, map[string]any{"reason": reason})
	s.a.Status = domain.StatusInProgress
}

func (s *story) approved(day, hour int) {
	t := s.ev(ActorChief, domain.ActionAssignmentApproved, day, hour, nil)
	s.a.CompletedAt = &t
	s.a.Status = domain.StatusDone
	s.progress = 100
}

// postponed: срок был origDue дней от сегодня, помощник перенёс его на текущий срок поручения.
func (s *story) postponed(day, hour, origDue int, reason string) {
	s.ev(ActorAssistant, domain.ActionAssignmentDeadlineChanged, day, hour, map[string]any{
		"from":   clock.AddDays(s.today, origDue).Format(time.DateOnly),
		"to":     s.a.DueOn.Format(time.DateOnly),
		"reason": reason,
	})
}

func (s *story) archived(day, hour int) {
	t := s.ev(ActorAssistant, domain.ActionAssignmentArchived, day, hour, nil)
	s.a.ArchivedAt = &t
}

// assignmentSpec — поручение: отдел, проект (-1 — без), даты в днях от сегодня и сценарий истории.
type assignmentSpec struct {
	dept, project   int
	title           string
	givenAgo, dueIn int
	script          func(s *story)
}

// Поручения идут по дате выдачи. Состав (15): исполнено 4 (одно в архиве), в работе в срок 4,
// на проверке 2, новых 2, просрочено 3; срок переносили у двух, одно возвращали и сдали заново.
// Сроки открытых поручений разложены по четырём ближайшим неделям (по два), отделы — от двух до трёх.
var assignmentSpecs = []assignmentSpec{
	{1, -1, "Подготовить отчёт по замерам уровня сигнала за третий квартал", 62, -40, func(s *story) {
		s.created(-62, 9)
		s.accepted(-61, 10)
		s.progressTo(-52, 16, 60)
		s.submitted(-42, 14, "Отчёт за третий квартал готов: по каждому району указаны средний уровень сигнала и места, где он ниже нормы. Файл лежит в общей папке отдела.")
		s.approved(-41, 11)
		s.archived(-30, 10)
	}},
	{4, 1, "Согласовать договор аренды площадок под базовые станции в горных посёлках", 48, -20, func(s *story) {
		s.created(-48, 9)
		s.accepted(-47, 11)
		s.postponed(-33, 11, -30, "Партнёр не успел прислать проект договора с приложениями, ждали ответа до конца ноября.")
		s.progressTo(-26, 15, 80)
		s.submitted(-22, 13, "Договор согласован с партнёром, замечания по срокам аренды и оплате учтены. Подписанная версия приложена к поручению.")
		s.approved(-21, 10)
	}},
	{0, 3, "Проверить мощность действующих источников бесперебойного питания на узлах связи", 41, -12, func(s *story) {
		s.created(-41, 9)
		s.accepted(-40, 10)
		s.progressTo(-24, 16, 90)
		s.submitted(-14, 15, "Проверено 18 узлов из 18. На четырёх узлах ёмкости не хватает на два часа работы, список с рекомендациями по замене в приложении.")
		s.approved(-13, 12)
	}},
	{3, -1, "Подготовить сводку по обращениям абонентов за ноябрь", 27, -6, func(s *story) {
		s.created(-27, 10)
		s.accepted(-26, 9)
		s.progressTo(-15, 14, 70)
		s.submitted(-8, 16, "Сводка по ноябрьским обращениям собрана: сравнение с октябрём, причины обращений, районы с наибольшим числом жалоб.")
		s.approved(-7, 10)
	}},
	{0, 3, "Установить резервные аккумуляторы на узлах связи южного района", 30, -4, func(s *story) {
		s.created(-30, 9)
		s.accepted(-29, 10)
		s.postponed(-12, 11, -10, "Поставка аккумуляторов задержалась на неделю, поставщик перенёс отгрузку.")
		s.progressTo(-18, 15, 25)
		s.progressTo(-3, 14, 45)
	}},
	{2, -1, "Рассмотреть жалобы абонентов на обрывы связи в вечерние часы", 20, -3, func(s *story) {
		s.created(-20, 9)
		s.accepted(-19, 10)
		s.progressTo(-5, 11, 60)
	}},
	{4, 4, "Согласовать с партнёром условия договора на разработку сайта", 9, -2, func(s *story) {
		s.created(-9, 10)
	}},
	{1, 1, "Проверить покрытие сигнала 4G в горных посёлках", 26, 2, func(s *story) {
		s.created(-26, 9)
		s.accepted(-25, 10)
		s.progressTo(-18, 15, 40)
		s.submitted(-12, 14, "Замеры сделаны в трёх посёлках из шести, уровень сигнала ниже нормы в двух из них. Таблица с результатами приложена.")
		s.returned(-10, 11, "Замеры только по трём посёлкам из шести. Добавьте остальные и приложите протокол измерений.")
		s.progressTo(-5, 12, 80)
		s.submitted(-1, 15, "Добавлены замеры по оставшимся трём посёлкам и протокол измерений. Покрытие ниже нормы в четырёх посёлках из шести, предложения по вышкам в приложении.")
	}},
	{1, -1, "Подготовить ежемесячный отчёт о качестве сигнала в городских сетях", 11, 9, func(s *story) {
		s.created(-11, 9)
		s.accepted(-10, 10)
		s.progressTo(-4, 15, 85)
		s.submitted(-2, 13, "Отчёт за декабрь собран по всем районам города, добавлены сравнение с ноябрём и список участков с провалами сигнала.")
	}},
	{5, 4, "Добавить на сайт форму онлайн-обращений абонентов", 15, 11, func(s *story) {
		s.created(-15, 9)
		s.accepted(-14, 11)
		s.progressTo(-3, 15, 55)
	}},
	{0, 0, "Провести профилактику опор базовых станций на западной линии", 10, 5, func(s *story) {
		s.created(-10, 10)
		s.accepted(-9, 9)
		s.progressTo(-3, 16, 35)
	}},
	{4, 1, "Проверить права на размещение оборудования на арендованных площадках", 6, 17, func(s *story) {
		s.created(-6, 9)
		s.accepted(-5, 12)
		s.progressTo(-1, 10, 20)
	}},
	{3, -1, "Подготовить годовой отчёт о деятельности Службы за 2026 год", 4, 24, func(s *story) {
		s.created(-4, 11)
		s.accepted(-3, 10)
		s.progressTo(-1, 16, 10)
	}},
	{2, 2, "Подготовить инструкцию для операторов единого центра обращений", 2, 19, func(s *story) {
		s.created(-2, 14)
	}},
	{5, 2, "Проверить безопасность подключения единого центра обращений к сети", 1, 26, func(s *story) {
		s.created(-1, 16)
	}},
}

// Build собирает данные относительно now. Чистая функция: ничего не пишет в БД.
func Build(now time.Time) Plan {
	today := clock.Today(clock.Fixed(now))
	p := Plan{Departments: departments, Users: users}

	for _, ps := range projectSpecs {
		updated := clock.At(clock.AddDays(today, -ps.updatedAgo), 15)
		if updated.After(now) {
			updated = now
		}
		created := clock.At(clock.AddDays(today, -ps.createdAgo), 10)
		pr := ProjectPlan{
			Name: ps.name, Partner: ps.partner, Contract: ps.contract, Stage: ps.stage, Dept: ps.dept,
			ContractUntil: clock.AddDays(today, ps.contractIn),
			Status:        ps.status, Progress: ps.progress, Description: ps.description,
			StartOn: clock.AddDays(today, -ps.startAgo), EndOn: clock.AddDays(today, ps.endIn),
			CreatedAt: created, UpdatedAt: updated,
			Events: []EventPlan{{Actor: ActorAssistant, Action: domain.ActionProjectCreated, At: created, Details: map[string]any{}}},
		}
		var changes []map[string]string
		if ps.prevStatus != "" {
			changes = append(changes, map[string]string{"field": "status", "from": ps.prevStatus, "to": ps.status})
		}
		changes = append(changes, map[string]string{"field": "progress", "from": strconv.Itoa(ps.prevProgress), "to": strconv.Itoa(ps.progress)})
		pr.Events = append(pr.Events, EventPlan{Actor: ActorAssistant, Action: domain.ActionProjectUpdated, At: updated,
			Details: map[string]any{"changes": changes}})
		p.Projects = append(p.Projects, pr)
	}

	for i, sp := range assignmentSpecs {
		o := AssignmentPlan{
			// год — от дня запуска, как у номеров, которые выдаёт само приложение (ПР-<год>-<порядковый>)
			Number:  fmt.Sprintf("ПР-%d-%03d", today.Year(), i+1),
			Title:   sp.title,
			Dept:    sp.dept,
			Project: sp.project,
			Status:  domain.StatusNew,
			GivenOn: clock.AddDays(today, -sp.givenAgo),
			DueOn:   clock.AddDays(today, sp.dueIn),
		}
		s := &story{a: &o, today: today, now: now}
		sp.script(s)
		o.Progress = s.progress
		// события по времени; при равном времени порядок сценария сохраняется
		sort.SliceStable(o.Events, func(a, b int) bool { return o.Events[a].At.Before(o.Events[b].At) })
		p.Assignments = append(p.Assignments, o)
	}
	return p
}
