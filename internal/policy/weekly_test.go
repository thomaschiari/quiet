package policy

import (
	"testing"
	"time"
)

func TestWeeklyEditsAndTransitions(t *testing.T) {
	db := State{}
	monday := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	create := Request{Op: "create", Name: "work", Kind: "recurring", Days: "weekdays", From: "10am", To: "1pm", Zone: "UTC", Enable: true, Domains: []string{"example.org", "bad name"}}
	if db.Apply(create, monday) == nil || len(db) > 0 {
		t.Fatal("partial creation")
	}
	create.Domains = create.Domains[:1]
	if e := db.Apply(create, monday); e != nil {
		t.Fatal(e)
	}
	edit := Request{Op: "schedule-add", Name: "work", Days: "daily", From: "2pm", To: "4pm"}
	if e := db.Apply(edit, monday); e != nil {
		t.Fatal(e)
	}
	for hour, active := range map[int]bool{9: false, 10: true, 12: true, 13: false, 14: true, 15: true, 16: false, 24*6 + 10: false, 24*6 + 14: true} {
		if db["work"].active(monday.Add(time.Duration(hour-9)*time.Hour)) != active {
			t.Fatal(hour)
		}
	}
	edit.Op = "schedule-set"
	edit.WindowID = 2
	edit.From = "13:00"
	if e := db.Apply(edit, monday); e != nil {
		t.Fatal(e)
	}
	if n, ok := db["work"].NextChange(monday.Add(time.Hour)); !ok || n.Hour() != 16 {
		t.Fatal(n)
	}
	if db.Apply(edit, monday.Add(time.Hour)) != Locked {
		t.Fatal("edited active")
	}
	edit.Op = "schedule-remove"
	if db.Apply(edit, monday.Add(time.Hour)) != Locked {
		t.Fatal("removed active")
	}
	if db.Apply(edit, monday) != nil || len(db["work"].Windows) != 1 {
		t.Fatal("remove")
	}
	edit.WindowID = 1
	if db.Apply(edit, monday) == nil {
		t.Fatal("removed last window")
	}
	for _, v := range []string{"0pm", "13pm", "4:70pm", "2", "24:00"} {
		if _, e := window("weekends", v, "9pm"); e == nil {
			t.Fatal(v)
		}
	}
}
