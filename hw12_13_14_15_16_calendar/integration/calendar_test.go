//go:build integration

package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
	_ "github.com/lib/pq"
)

func request(t *testing.T, method, path string, body []byte, code int) []byte {
	t.Helper()
	url := os.Getenv("CALENDAR_URL") + path
	req, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	client := http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != code {
		t.Fatal(path, res.StatusCode, string(data), err)
	}

	return data
}

func TestCalendar(t *testing.T) {
	db, err := sql.Open("postgres", os.Getenv("CALENDAR_DSN"))
	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	start := time.Now().UTC().Add(10 * time.Minute).Truncate(time.Second)
	id := fmt.Sprint(start.UnixNano())
	reminder := time.Hour
	e := storage.Event{ID: id, Title: "test", UserID: id, Start: start, End: start.Add(time.Hour), RemindBefore: &reminder}
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}

	request(t, "POST", "/events", data, 204)
	defer request(t, "DELETE", "/events/"+id+"?user_id="+id, nil, 204)

	request(t, "POST", "/events", data, 409)
	e.ID += "x"
	other, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}

	request(t, "POST", "/events", other, 409)
	request(t, "POST", "/events", []byte("{}"), 400)

	for _, period := range []string{"day", "week", "month"} {
		date := start.Format(time.DateOnly)

		if period == "month" {
			date = start.Format("2006-01") + "-01"
		}

		body := request(t, "GET", "/events/"+period+"?date="+date, nil, 200)
		var events []storage.Event

		if err = json.Unmarshal(body, &events); err != nil || len(events) != 1 || events[0].ID != id {
			t.Fatal(period, string(body), err)
		}
	}

	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) {
		var sent bool

		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM deliveries WHERE event_id=$1)", id).Scan(&sent)
		if err != nil {
			t.Fatal(err)
		}

		if sent {
			return
		}

		time.Sleep(250 * time.Millisecond)
	}

	t.Fatal("sender did not confirm delivery")
}

func TestPeriodBoundaries(t *testing.T) {
	start := time.Date(time.Now().UTC().Year()+1, time.February, 1, 0, 0, 0, 0, time.UTC)
	owner := fmt.Sprint(time.Now().UnixNano())

	for _, tc := range []struct {
		period string
		end    time.Time
	}{
		{"day", start.AddDate(0, 0, 1)},
		{"week", start.AddDate(0, 0, 7)},
		{"month", start.AddDate(0, 1, 0)},
	} {
		t.Run(tc.period, func(t *testing.T) {
			for i, at := range []time.Time{start, tc.end} {
				id := fmt.Sprintf("%s-%d", owner, i)
				event := storage.Event{ID: id, UserID: owner, Title: "boundary", Start: at, End: at.Add(time.Hour)}
				body, err := json.Marshal(event)
				if err != nil {
					t.Fatal(err)
				}

				request(t, "POST", "/events", body, 204)
				defer request(t, "DELETE", "/events/"+id+"?user_id="+owner, nil, 204)
			}

			body := request(t, "GET", "/events/"+tc.period+"?date="+start.Format(time.DateOnly), nil, 200)
			var events []storage.Event
			if err := json.Unmarshal(body, &events); err != nil {
				t.Fatal(err)
			}

			if len(events) != 1 || events[0].ID != owner+"-0" {
				t.Fatalf("expected only the first boundary, got %s", body)
			}
		})
	}
}
