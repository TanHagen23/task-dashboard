// Русский словарь интерфейса. Все тексты экранов живут здесь, а не в компонентах.
// Подписи взяты из макетов, термины из русской части ТЗ.
// Чтобы добавить таджикский: создать tg.ts с тем же набором ключей и подключить в index.ts.
// Компилятор не даст пропустить ключ.
export const ru = {
  app: {
    title: "Дашборд руководителя",
    org: "Служба связи",
    sampleBadge: "Демонстрационные данные",
  },

  common: {
    loading: "Загрузка…",
    retry: "Повторить",
    serverUnavailable: "Сервер недоступен",
    loadError: "Не удалось загрузить данные",
  },

  auth: {
    login: "Логин",
    password: "Пароль",
    signIn: "Войти",
    logout: "Выйти",
    quickLogin: "Быстрый вход (режим разработки)",
    invalidCredentials: "Неверный логин или пароль",
    failed: "Не удалось войти. Проверьте, что сервер запущен.",
  },

  access: {
    denied: "Нет доступа к этому разделу",
    goHome: "Перейти в свой раздел",
  },

  error: {
    title: "Что-то пошло не так",
    text: "Страницу не удалось показать. Попробуйте перезагрузить.",
    reload: "Перезагрузить",
  },

  nav: {
    label: "Разделы",
    dashboard: "Дашборд",
    assignments: "Поручения",
    projects: "Проекты",
    myAssignments: "Мои поручения",
  },

  role: {
    chief: "Начальник Службы",
    assistant: "Помощник",
    executor: "Исполнитель",
  },

  // Поля поручения (таблицы на дашборде и в «Моих поручениях»)
  assignment: {
    number: "Номер",
    title: "Поручение",
    givenBy: "Кто дал",
    givenOn: "Дата поручения",
    givenByOn: "Кто дал · дата поручения",
    due: "Срок",
    assignee: "Ответственный",
    status: "Статус",
    progress: "Исполнение",
    empty: "Поручений нет.",
  },

  // Статусы. «Просрочено» не хранится в БД, а вычисляется по сроку.
  status: {
    new: "Новое",
    in_progress: "В работе",
    in_review: "На проверке",
    done: "Исполнено",
    overdue: "Просрочено",
  },

  // Кнопки действий
  action: {
    accept: "Принято",
    updateStatus: "Обновить статус",
    submitForReview: "Сдать на проверку",
    approve: "Подтвердить исполнение",
    returnForRework: "Вернуть на доработку",
  },

  dashboard: {
    projectsCard: "Проекты",
    projectsCardNote: "активные",
    partnersCount: "компаний-партнёров",
    assignmentsByStatus: "Поручения по статусам",
    assignmentsByDepartment: "Поручения по отделам",
    assignmentsTable: "Поручения",
    projectsAndPartners: "Проекты и партнёры",
    overdueCount: "просрочено",
    inReviewOverdue: "из них срок прошёл:",
    inReviewNote: "ждут вашего решения",
    totalNote: "всего поручений:",
    donutCaption: "всего",
    noDepartment: "Без отдела",
    weeksTitle: "Сроки на 4 недели",
    weeksNote: "Поручения по сроку, неделями начиная с сегодня",
    weeksEmpty: "На ближайшие 4 недели сроков нет.",
    updatedAt: "Обновлено в",
    stale: "Не удалось обновить данные. На экране данные на",
    empty: "Поручений пока нет. Когда помощник внесёт поручение, здесь появятся цифры, диаграммы и таблица.",
  },

  myAssignments: {
    title: "Мои поручения",
    responsible: "Ответственный",
    newFromChief: "Новое поручение от начальника Службы",
    dueShort: "срок",
    footnote:
      "Ответственный видит только свои поручения. Изменения статуса отображаются на дашборде руководителя.",
  },

  project: {
    name: "Название проекта",
    shortName: "Проект",
    partner: "Компания-партнёр",
    company: "Компания",
    contract: "Договор",
    stage: "Этап",
    progress: "Процент исполнения",
    status: "Статус",
    lastUpdate: "Последнее обновление",
    empty: "Проектов пока нет.",
  },

  projectStatus: {
    on_track: "По плану",
    delayed: "Задержка",
    at_risk: "Риск",
  },
};

type DeepString<T> = { [K in keyof T]: T[K] extends string ? string : DeepString<T[K]> };

/** Форма словаря: любой язык обязан содержать те же ключи. */
export type Dict = DeepString<typeof ru>;
