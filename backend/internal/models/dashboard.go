package models

import "taskdashboard/internal/domain"

// Dashboard — ответ GET /api/dashboard: всё для экрана начальника из одного чтения БД.
type Dashboard struct {
	UpdatedAt string `json:"updatedAt"` // когда посчитано: RFC 3339, время Душанбе
	Total     int    `json:"total"`
	// Segments — непересекающиеся сегменты (domain.BucketOf), сумма равна Total.
	Segments map[domain.Bucket]int `json:"segments"`
	// InReviewOverdue — «на проверке» с прошедшим сроком: в сегмент «просрочено» они не входят.
	InReviewOverdue int               `json:"inReviewOverdue"`
	Departments     []DepartmentCount `json:"departments"`
	Weeks           []WeekCount       `json:"weeks"`
	Items           []AssignmentView  `json:"items"`
}

type DepartmentCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// WeekCount — сколько поручений со сроком с From по To включительно.
type WeekCount struct {
	From  string `json:"from"` // ГГГГ-ММ-ДД
	To    string `json:"to"`
	Count int    `json:"count"`
}
