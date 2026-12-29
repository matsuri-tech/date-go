package mdate

import (
	"reflect"
	"testing"
	"time"
)

func TestDatesMerge(t *testing.T) {
	feb28 := NewDate(2024, time.February, 28)
	feb29 := NewDate(2024, time.February, 29)
	mar1 := NewDate(2024, time.March, 1)
	mar2 := NewDate(2024, time.March, 2)
	left := Dates{mar1, feb29, mar1}
	right := Dates{feb28, feb29, mar2, feb28}
	leftBefore := append(Dates(nil), left...)
	rightBefore := append(Dates(nil), right...)

	got := left.Merge(right)
	want := Dates{mar1, feb29, feb28, mar2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge() = %v, want %v", got, want)
	}
	got[0] = feb28
	if !reflect.DeepEqual(left, leftBefore) || !reflect.DeepEqual(right, rightBefore) {
		t.Fatal("Merge result must not share writable slice storage with either input")
	}
}

func TestDatesMergeCalendarEquality(t *testing.T) {
	tokyo := time.FixedZone("JST", 9*60*60)
	utc := NewDate(2024, time.February, 29)
	sameDay := Date{time.Date(2024, time.February, 29, 15, 0, 0, 0, tokyo)}
	nextDay := Date{time.Date(2024, time.March, 1, 0, 0, 0, 0, tokyo)}
	sameInstantOtherDay := Date{nextDay.Time.UTC()}
	got := Dates{utc}.Merge(Dates{sameDay, sameInstantOtherDay, nextDay})
	want := Dates{utc, nextDay}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge() = %#v, want %#v", got, want)
	}
}

func TestDatesMergeEmpty(t *testing.T) {
	day := NewDate(2024, time.February, 29)
	for _, tt := range []struct {
		left, right Dates
		want        Dates
	}{
		{nil, nil, Dates{}},
		{nil, Dates{day, day}, Dates{day}},
		{Dates{day, day}, nil, Dates{day}},
	} {
		if got := tt.left.Merge(tt.right); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Merge(%v, %v) = %v, want %v", tt.left, tt.right, got, tt.want)
		}
	}
}
