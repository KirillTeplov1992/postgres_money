package handlers

import (
	"postgres_money/internal/reports/models"
	"time"
)

func(h *handler) GetListOfDates(begin, end time.Time) []models.Dates{
	endLimit := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, end.Location())

	DatesRange := []models.Dates{
		models.Dates{Title: "Весь период", Begin: begin, End: end},
	}

	for !begin.After(endLimit){
		startMonth := begin
		endMonth := startMonth.AddDate(0, 1, -1)

		DatesRange = append(DatesRange, models.Dates{
			Title: startMonth.Format("January 2006"),
			Begin: startMonth,
			End: endMonth,
		})

		begin = startMonth.AddDate(0, 1, 0)
	}

	return DatesRange
}

func (h *handler) GetBeginEnd()(string, string){
	today := time.Now()
	year, month, _ := time.Now().Date()
	firstThisMonth := time.Date(year, month, 1, 0, 0, 0, 0, time.Now().Location())
	lastDayMonth := firstThisMonth.AddDate(0, 1, -1)
	octFirst := time.Date(time.Now().Year(), time.October, 1, 0, 0, 0, 0, time.Now().Location())
	lastYearOct1 := time.Date(time.Now().Year() - 1, time.October, 1, 0, 0, 0, 0, time.Now().Location())

	layout := "2006-01-02"

	var begin, end string

	if today.Before(octFirst){
		begin = lastYearOct1.Format(layout)
		end = lastDayMonth.Format(layout)
	} else{
		begin = octFirst.Format(layout)
		end = lastDayMonth.Format(layout)
	}

	return begin, end
}

func(h *handler) GetBeginEndTime()(time.Time, time.Time){
	today := time.Now()
	year, month, _ := time.Now().Date()
	firstThisMonth := time.Date(year, month, 1, 0, 0, 0, 0, time.Now().Location())
	lastDayMonth := firstThisMonth.AddDate(0, 1, -1)
	octFirst := time.Date(time.Now().Year(), time.October, 1, 0, 0, 0, 0, time.Now().Location())
	lastYearOct1 := time.Date(time.Now().Year() - 1, time.October, 1, 0, 0, 0, 0, time.Now().Location())

	var begin, end time.Time

	if today.Before(octFirst){
		begin = lastYearOct1
		end = lastDayMonth
	} else{
		begin = octFirst
		end = lastDayMonth
	}

	return begin, end
}