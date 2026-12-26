package calendardomain

import (
	"sort"
	"time"

	"cloud.google.com/go/civil"
	"github.com/samber/lo"
	timetabledomain "github.com/twin-te/twin-te/back/module/timetable/domain"
	unifieddomain "github.com/twin-te/twin-te/back/module/unified/domain"
)

type Schedule struct {
	StartTime  civil.DateTime
	EndTime    civil.DateTime
	Weekday    time.Weekday
	Until      civil.DateTime
	Exceptions []civil.DateTime
	Additions  []civil.DateTime
	Location   string
}

func nextWeekday(date civil.Date, weekday time.Weekday) civil.Date {
	current := date
	for {
		if current.In(JST).Weekday() == weekday {
			return current
		}
		current = current.AddDays(1)
	}
}

func newCivilDateTime(date civil.Date, t civil.Time) civil.DateTime {
	return civil.DateTime{Date: date, Time: t}
}

func GetSchedules(modules []SchoolCalendarModule, ss []timetabledomain.Schedule) []Schedule {
	type item struct {
		module      timetabledomain.Module
		day         time.Weekday
		periodStart timetabledomain.Period
		periodEnd   timetabledomain.Period
		location    string
	}

	items := make([]item, 0, len(ss))
	for _, s := range ss {
		if s.Day.IsSpecial() || s.Period < 1 || s.Period > 8 {
			continue
		}
		items = append(items, item{
			module:      s.Module,
			day:         s.Day.Weekday(),
			periodStart: s.Period,
			periodEnd:   s.Period,
			location:    s.Locations,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].module != items[j].module {
			return items[i].module < items[j].module
		}
		if items[i].day != items[j].day {
			return items[i].day < items[j].day
		}
		return items[i].periodStart < items[j].periodStart
	})

	removed := make(map[int]struct{}, len(items))

	for i := range items {
		if _, ok := removed[i]; ok {
			continue
		}
		item := &items[i]
		for j := i + 1; j < len(items); j++ {
			v := items[j]
			if item.day != v.day || item.module != v.module || item.location != v.location || item.periodEnd+1 != v.periodStart {
				continue
			}
			item.periodEnd = v.periodEnd
			removed[j] = struct{}{}
		}
	}

	result := make([]Schedule, 0, len(items)-len(removed))
	for i, item := range items {
		if _, ok := removed[i]; ok {
			continue
		}

		// Schedules are not merged across modules, so that vacations between them are never included.
		// SpringVacation appears twice in an academic year, and classes are held in the latter one, not in April.
		m, _, ok := lo.FindLastIndexOf(modules, func(m SchoolCalendarModule) bool {
			return m.Module == unifieddomain.TimetableModuleToSchoolCalendarModule[item.module]
		})
		if !ok {
			continue
		}

		date := nextWeekday(m.Start, item.day)
		periodStart := GetPeriodStart(item.periodStart)

		var exceptions, additions []civil.DateTime
		for _, d := range m.Exceptions[item.day] {
			exceptions = append(exceptions, newCivilDateTime(d, periodStart))
		}
		for _, d := range m.Additions[item.day] {
			additions = append(additions, newCivilDateTime(d, periodStart))
		}

		result = append(result, Schedule{
			StartTime:  newCivilDateTime(date, periodStart),
			EndTime:    newCivilDateTime(date, GetPeriodEnd(item.periodEnd)),
			Weekday:    item.day,
			Until:      newCivilDateTime(m.End, civil.Time{Hour: 23, Minute: 59}),
			Exceptions: exceptions,
			Additions:  additions,
			Location:   item.location,
		})
	}
	return result
}
