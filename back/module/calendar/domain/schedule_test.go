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

func TestGetSchedulesExcludesVacations(t *testing.T) {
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

	modules := []SchoolCalendarModule{
		newModule(schoolcalendardomain.ModuleSpringVacation, date(2026, time.April, 1), date(2026, time.April, 5)),
		newModule(schoolcalendardomain.ModuleSpringA, date(2026, time.April, 6), date(2026, time.May, 25)),
		newModule(schoolcalendardomain.ModuleSpringB, date(2026, time.May, 26), date(2026, time.July, 1)),
		newModule(schoolcalendardomain.ModuleSpringC, date(2026, time.July, 2), date(2026, time.August, 7)),
		newModule(schoolcalendardomain.ModuleSummerVacation, date(2026, time.August, 8), date(2026, time.September, 30)),
		newModule(schoolcalendardomain.ModuleFallA, date(2026, time.October, 1), date(2026, time.November, 11)),
		newModule(schoolcalendardomain.ModuleFallB, date(2026, time.November, 12), date(2026, time.December, 24)),
		newModule(schoolcalendardomain.ModuleWinterVacation, date(2026, time.December, 25), date(2027, time.January, 5)),
		newModule(schoolcalendardomain.ModuleFallC, date(2027, time.January, 6), date(2027, time.February, 16)),
		newModule(schoolcalendardomain.ModuleSpringVacation, date(2027, time.February, 17), date(2027, time.March, 31)),
	}
	// Events on school days must be kept along with the dates excluded for the vacation.
	modules[8].AddException(time.Monday, date(2027, time.January, 11))
	modules[8].AddAddition(time.Monday, date(2027, time.January, 13))
	// Substitute days in the vacation must be ignored.
	modules[7].AddException(time.Monday, date(2026, time.December, 28))
	modules[7].AddAddition(time.Monday, date(2026, time.December, 25))

	fallABC := []timetabledomain.Module{timetabledomain.ModuleFallA, timetabledomain.ModuleFallB, timetabledomain.ModuleFallC}

	tests := []struct {
		name           string
		modules        []timetabledomain.Module
		day            timetabledomain.Day
		wantStart      civil.Date
		wantUntil      civil.Date
		wantExceptions []civil.Date
		wantAdditions  []civil.Date
	}{
		{
			name:           "FallABC on Monday",
			modules:        fallABC,
			day:            timetabledomain.DayMon,
			wantStart:      date(2026, time.October, 5),
			wantUntil:      date(2027, time.February, 16),
			wantExceptions: []civil.Date{date(2026, time.December, 28), date(2027, time.January, 4), date(2027, time.January, 11)},
			wantAdditions:  []civil.Date{date(2027, time.January, 13)},
		},
		{
			name:           "FallABC on Tuesday includes the last day of the vacation",
			modules:        fallABC,
			day:            timetabledomain.DayTue,
			wantStart:      date(2026, time.October, 6),
			wantUntil:      date(2027, time.February, 16),
			wantExceptions: []civil.Date{date(2026, time.December, 29), date(2027, time.January, 5)},
		},
		{
			name:           "FallBC on Friday includes the first day of the vacation",
			modules:        fallABC[1:],
			day:            timetabledomain.DayFri,
			wantStart:      date(2026, time.November, 13),
			wantUntil:      date(2027, time.February, 16),
			wantExceptions: []civil.Date{date(2026, time.December, 25), date(2027, time.January, 1)},
		},
		{
			name:      "FallAB does not reach the vacation",
			modules:   fallABC[:2],
			day:       timetabledomain.DayMon,
			wantStart: date(2026, time.October, 5),
			wantUntil: date(2026, time.December, 24),
		},
		{
			name:      "SpringC and FallA",
			modules:   []timetabledomain.Module{timetabledomain.ModuleSpringC, timetabledomain.ModuleFallA},
			day:       timetabledomain.DayMon,
			wantStart: date(2026, time.July, 6),
			wantUntil: date(2026, time.November, 11),
			wantExceptions: []civil.Date{
				date(2026, time.August, 10), date(2026, time.August, 17), date(2026, time.August, 24), date(2026, time.August, 31),
				date(2026, time.September, 7), date(2026, time.September, 14), date(2026, time.September, 21), date(2026, time.September, 28),
			},
		},
		{
			name:      "class held in the summer vacation",
			modules:   []timetabledomain.Module{timetabledomain.ModuleSummerVacation},
			day:       timetabledomain.DayMon,
			wantStart: date(2026, time.August, 10),
			wantUntil: date(2026, time.September, 30),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ss := make([]timetabledomain.Schedule, len(tt.modules))
			for i, m := range tt.modules {
				ss[i] = timetabledomain.Schedule{Module: m, Day: tt.day, Period: 1}
			}

			got := GetSchedules(modules, ss)
			if len(got) != 1 {
				t.Fatalf("expected 1 schedule, got %d", len(got))
			}

			if got[0].StartTime.Date != tt.wantStart || got[0].Until.Date != tt.wantUntil {
				t.Errorf("expected %v - %v, got %v - %v", tt.wantStart, tt.wantUntil, got[0].StartTime.Date, got[0].Until.Date)
			}

			// Exclusions only take effect when they match the start time of the occurrences.
			withStartTime := func(dates []civil.Date) []civil.DateTime {
				var ret []civil.DateTime
				for _, d := range dates {
					ret = append(ret, civil.DateTime{Date: d, Time: got[0].StartTime.Time})
				}
				return ret
			}
			if want := withStartTime(tt.wantExceptions); !slices.Equal(got[0].Exceptions, want) {
				t.Errorf("expected exceptions %v, got %v", want, got[0].Exceptions)
			}
			if want := withStartTime(tt.wantAdditions); !slices.Equal(got[0].Additions, want) {
				t.Errorf("expected additions %v, got %v", want, got[0].Additions)
			}
		})
	}
}
