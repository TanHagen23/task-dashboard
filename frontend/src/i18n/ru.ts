// Русский словарь интерфейса. Все тексты экранов живут здесь, а не в компонентах.
// Подписи взяты из макетов, термины из русской части ТЗ.
// Чтобы добавить таджикский: создать tg.ts с тем же набором ключей и подключить в index.ts.
// Компилятор не даст пропустить ключ.
export const ru = {
  app: {
    title: "Дашборд руководителя",
    org: "Служба связи",
    sampleBadge: "Демонстрационные данные",
    underConstruction: "Дашборд находится в разработке.",
  },

  system: {
    title: "Состояние системы",
    server: "Сервер",
    database: "База данных",
    schema: "Версия схемы",
    checking: "Проверка…",
    ok: "работает",
    unavailable: "недоступен",
    error: "ошибка",
  },

  role: {
    chief: "Начальник Службы",
    assistant: "Помощник",
    executor: "Исполнитель",
  },

  // Поля поручения (таблицы на дашборде и в «Моих поручениях»)
  order: {
    number: "Номер",
    title: "Поручение",
    givenBy: "Кто дал",
    givenOn: "Дата поручения",
    givenByOn: "Кто дал · дата поручения",
    due: "Срок",
    assignee: "Ответственный",
    status: "Статус",
    progress: "Исполнение",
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
    ordersCard: "Поручения",
    ordersCardNote: "в работе",
    projectsCard: "Проекты",
    projectsCardNote: "активные",
    partnersCount: "компаний-партнёров",
    ordersByStatus: "Поручения по статусам",
    ordersByDepartment: "Поручения по отделам",
    ordersTable: "Поручения",
    projectsAndPartners: "Проекты и партнёры",
    overdueCount: "просрочено",
  },

  myOrders: {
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
