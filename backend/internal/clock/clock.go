// Package clock даёт «сегодня» по календарю Душанбе (UTC+5) и подменяемые часы для тестов.
package clock

import (
	"time"
	_ "time/tzdata" // на Windows нет системной базы часовых поясов
)

const Zone = "Asia/Dushanbe"

var loc = func() *time.Location {
	l, err := time.LoadLocation(Zone)
	if err != nil {
		panic("clock: " + err.Error())
	}
	return l
}()

// Location возвращает часовой пояс Службы.
func Location() *time.Location { return loc }

type Clock interface{ Now() time.Time }

type System struct{}

func (System) Now() time.Time { return time.Now() }

// Fixed — часы с неподвижным временем, для тестов.
type Fixed time.Time

func (f Fixed) Now() time.Time { return time.Time(f) }

// Today возвращает сегодняшнюю календарную дату в Душанбе как время 00:00 UTC.
// Так же pgx читает колонки DATE, поэтому даты можно сравнивать напрямую.
func Today(c Clock) time.Time {
	n := c.Now().In(loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// AddDays сдвигает календарную дату на n дней (n может быть отрицательным).
func AddDays(d time.Time, n int) time.Time { return d.AddDate(0, 0, n) }

// At собирает момент времени в Душанбе: дата d (как из Today) и час hour.
func At(d time.Time, hour int) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, loc)
}
