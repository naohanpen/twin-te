package calendardomain

import (
	"slices"
	"testing"
	"time"

	"cloud.google.com/go/civil"
	schoolcalendardomain "github.com/twin-te/twin-te/back/module/schoolcalendar/domain"
	timetabledomain "github.com/twin-te/twin-te/back/module/timetable/domain"
)

func TestGetSchedulesNighttimePeriods(t *testing.T) {
	modules := []SchoolCalendarModule{
		{
			Module:     schoolcalendardomain.ModuleSpringA,
			Start:      civil.Date{Year: 2026, Month: time.April, Day: 6},
			End:        civil.Date{Year: 2026, Month: time.May, Day: 25},
			Exceptions: map[time.Weekday][]civil.Date{},
			Additions:  map[time.Weekday][]civil.Date{},
		},
	}
	date := civil.Date{Year: 2026, Month: time.April, Day: 6}

	tests := []struct {
		name    string
		periods []timetabledomain.Period
		start   civil.Time
		end     civil.Time
	}{
		{name: "period 7", periods: []timetabledomain.Period{7}, start: civil.Time{Hour: 18, Minute: 0}, end: civil.Time{Hour: 19, Minute: 15}},
		{name: "period 8", periods: []timetabledomain.Period{8}, start: civil.Time{Hour: 19, Minute: 20}, end: civil.Time{Hour: 20, Minute: 35}},
		{name: "periods 6 and 7", periods: []timetabledomain.Period{6, 7}, start: civil.Time{Hour: 16, Minute: 45}, end: civil.Time{Hour: 19, Minute: 15}},
		{name: "periods 7 and 8", periods: []timetabledomain.Period{7, 8}, start: civil.Time{Hour: 18, Minute: 0}, end: civil.Time{Hour: 20, Minute: 35}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ss := make([]timetabledomain.Schedule, len(tt.periods))
			for i, p := range tt.periods {
				ss[i] = timetabledomain.Schedule{Module: timetabledomain.ModuleSpringA, Day: timetabledomain.DayMon, Period: p}
			}

			got := GetSchedules(modules, ss)
			if len(got) != 1 {
				t.Fatalf("expected 1 schedule, got %d", len(got))
			}

			wantStart := civil.DateTime{Date: date, Time: tt.start}
			wantEnd := civil.DateTime{Date: date, Time: tt.end}
			if got[0].StartTime != wantStart || got[0].EndTime != wantEnd {
				t.Errorf("expected %v - %v, got %v - %v", wantStart, wantEnd, got[0].StartTime, got[0].EndTime)
			}
		})
	}
}

func TestGetSchedulesSplitsByModule(t *testing.T) {
	newModule := func(module schoolcalendardomain.Module, start, end civil.Date) SchoolCalendarModule {
		return SchoolCalendarModule{
			Module:     module,
			Start:      start,
			End:        end,
			Exceptions: map[time.Weekday][]civil.Date{},
			Additions:  map[time.Weekday][]civil.Date{},
		}
	}
	date := func(year int, month time.Month, day int) civil.Date {
		return civil.Date{Year: year, Month: month, Day: day}
	}

	springC := newModule(schoolcalendardomain.ModuleSpringC, date(2026, time.July, 2), date(2026, time.August, 7))
	summerVacation := newModule(schoolcalendardomain.ModuleSummerVacation, date(2026, time.August, 8), date(2026, time.September, 30))
	fallA := newModule(schoolcalendardomain.ModuleFallA, date(2026, time.October, 1), date(2026, time.November, 11))
	fallB := newModule(schoolcalendardomain.ModuleFallB, date(2026, time.November, 12), date(2026, time.December, 24))
	winterVacation := newModule(schoolcalendardomain.ModuleWinterVacation, date(2026, time.December, 25), date(2027, time.January, 5))
	fallC := newModule(schoolcalendardomain.ModuleFallC, date(2027, time.January, 6), date(2027, time.February, 16))

	fallA.AddException(time.Monday, date(2026, time.October, 12))
	fallA.AddAddition(time.Monday, date(2026, time.October, 15))
	fallC.AddException(time.Monday, date(2027, time.January, 11))
	fallC.AddAddition(time.Monday, date(2027, time.January, 13))

	aprilSpringVacation := newModule(schoolcalendardomain.ModuleSpringVacation, date(2026, time.April, 1), date(2026, time.April, 5))
	springVacation := newModule(schoolcalendardomain.ModuleSpringVacation, date(2027, time.February, 17), date(2027, time.March, 31))

	modules := []SchoolCalendarModule{aprilSpringVacation, springC, summerVacation, fallA, fallB, winterVacation, fallC, springVacation}

	type want struct {
		start      civil.Date
		until      civil.Date
		exceptions []civil.Date
		additions  []civil.Date
	}

	wantFallA := want{
		start:      date(2026, time.October, 5),
		until:      date(2026, time.November, 11),
		exceptions: []civil.Date{date(2026, time.October, 12)},
		additions:  []civil.Date{date(2026, time.October, 15)},
	}
	wantFallB := want{
		start: date(2026, time.November, 16),
		until: date(2026, time.December, 24),
	}
	wantFallC := want{
		start:      date(2027, time.January, 11),
		until:      date(2027, time.February, 16),
		exceptions: []civil.Date{date(2027, time.January, 11)},
		additions:  []civil.Date{date(2027, time.January, 13)},
	}

	tests := []struct {
		name    string
		modules []timetabledomain.Module
		periods []timetabledomain.Period
		wants   []want
	}{
		{
			name:    "FallABC",
			modules: []timetabledomain.Module{timetabledomain.ModuleFallA, timetabledomain.ModuleFallB, timetabledomain.ModuleFallC},
			periods: []timetabledomain.Period{1},
			wants:   []want{wantFallA, wantFallB, wantFallC},
		},
		{
			name:    "FallAB, which is not separated by a vacation",
			modules: []timetabledomain.Module{timetabledomain.ModuleFallA, timetabledomain.ModuleFallB},
			periods: []timetabledomain.Period{1},
			wants:   []want{wantFallA, wantFallB},
		},
		{
			name:    "SpringC and FallA",
			modules: []timetabledomain.Module{timetabledomain.ModuleSpringC, timetabledomain.ModuleFallA},
			periods: []timetabledomain.Period{1},
			wants: []want{
				{start: date(2026, time.July, 6), until: date(2026, time.August, 7)},
				wantFallA,
			},
		},
		{
			name:    "SummerVacation and SpringVacation, which is not the one in April",
			modules: []timetabledomain.Module{timetabledomain.ModuleSummerVacation, timetabledomain.ModuleSpringVacation},
			periods: []timetabledomain.Period{1},
			wants: []want{
				{start: date(2026, time.August, 10), until: date(2026, time.September, 30)},
				{start: date(2027, time.February, 22), until: date(2027, time.March, 31)},
			},
		},
		{
			name:    "consecutive periods are still merged within each module",
			modules: []timetabledomain.Module{timetabledomain.ModuleFallB, timetabledomain.ModuleFallC},
			periods: []timetabledomain.Period{1, 2},
			wants:   []want{wantFallB, wantFallC},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ss []timetabledomain.Schedule
			for _, m := range tt.modules {
				for _, p := range tt.periods {
					ss = append(ss, timetabledomain.Schedule{Module: m, Day: timetabledomain.DayMon, Period: p})
				}
			}

			got := GetSchedules(modules, ss)
			if len(got) != len(tt.wants) {
				t.Fatalf("expected %d schedules, got %d", len(tt.wants), len(got))
			}

			startTime := GetPeriodStart(tt.periods[0])
			endTime := GetPeriodEnd(tt.periods[len(tt.periods)-1])
			withStartTime := func(dates []civil.Date) []civil.DateTime {
				var ret []civil.DateTime
				for _, d := range dates {
					ret = append(ret, civil.DateTime{Date: d, Time: startTime})
				}
				return ret
			}

			for i, want := range tt.wants {
				if wantStart := (civil.DateTime{Date: want.start, Time: startTime}); got[i].StartTime != wantStart {
					t.Errorf("schedule %d: expected start %v, got %v", i, wantStart, got[i].StartTime)
				}
				if wantEnd := (civil.DateTime{Date: want.start, Time: endTime}); got[i].EndTime != wantEnd {
					t.Errorf("schedule %d: expected end %v, got %v", i, wantEnd, got[i].EndTime)
				}
				if got[i].Until.Date != want.until {
					t.Errorf("schedule %d: expected until %v, got %v", i, want.until, got[i].Until.Date)
				}
				if wantExceptions := withStartTime(want.exceptions); !slices.Equal(got[i].Exceptions, wantExceptions) {
					t.Errorf("schedule %d: expected exceptions %v, got %v", i, wantExceptions, got[i].Exceptions)
				}
				if wantAdditions := withStartTime(want.additions); !slices.Equal(got[i].Additions, wantAdditions) {
					t.Errorf("schedule %d: expected additions %v, got %v", i, wantAdditions, got[i].Additions)
				}
			}
		})
	}
}
