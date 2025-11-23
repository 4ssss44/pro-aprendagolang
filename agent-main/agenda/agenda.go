package agenda

import (
	"context"
	"strings"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func CheckAvailability(calendarID, date string) (bool, error) {
	service, err := calendar.NewService(context.Background(), option.WithScopes(calendar.CalendarScope))
	if err != nil {
		return false, err
	}

	dateObj, err := time.Parse("2006-01-02 15:04", date)
	if err != nil {
		return false, err
	}

	loc, _ := time.LoadLocation("America/Sao_Paulo")
	startDateObj := time.Date(dateObj.Year(), dateObj.Month(), dateObj.Day(), dateObj.Hour(), dateObj.Minute(), 0, 0, loc)
	endDateObj := startDateObj.Add(time.Hour * 1)

	evs, err := service.Events.List(calendarID).
		TimeMin(startDateObj.Format(time.RFC3339)).
		TimeMax(endDateObj.Format(time.RFC3339)).
		SingleEvents(true).
		OrderBy("startTime").
		Do()

	if err != nil {
		if strings.Contains(err.Error(), "Error 404") {
			return true, nil
		}
		return false, err
	}

	return len(evs.Items) == 0, nil
}

func CreateEvent(calendarID, title, date string) (*calendar.Event, error) {
	service, err := calendar.NewService(context.Background(), option.WithScopes(calendar.CalendarScope))
	if err != nil {
		return nil, err
	}

	dateObj, err := time.Parse("2006-01-02 15:04", date)
	if err != nil {
		return nil, err
	}

	loc, _ := time.LoadLocation("America/Sao_Paulo")
	startDateObj := time.Date(dateObj.Year(), dateObj.Month(), dateObj.Day(), dateObj.Hour(), dateObj.Minute(), 0, 0, loc)
	endDateObj := startDateObj.Add(time.Hour * 1)

	event := &calendar.Event{
		Summary: title,
		Start: &calendar.EventDateTime{
			DateTime: startDateObj.Format(time.RFC3339),
			TimeZone: "UTC",
		},
		End: &calendar.EventDateTime{
			DateTime: endDateObj.Format(time.RFC3339),
			TimeZone: "UTC",
		},
	}

	createdEvent, err := service.Events.Insert(calendarID, event).Do()
	if err != nil {
		return nil, err
	}

	return createdEvent, nil
}
