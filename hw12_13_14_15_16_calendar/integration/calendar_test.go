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
	defer request(t, "DELETE", "/events/"+id, nil, 204)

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
