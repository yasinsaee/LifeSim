package domain

import "fmt"

type Date struct {
	Year  int `bson:"year" json:"year"`
	Month int `bson:"month" json:"month"`
	Day   int `bson:"day" json:"day"`
}

func NewDate(year, month, day int) (Date, error) {
	if year < 1 || month < 1 || month > 12 || day < 1 {
		return Date{}, ErrInvalidDate
	}

	if day > daysInMonth(year, month) {
		return Date{}, ErrInvalidDate
	}

	return Date{
		Year:  year,
		Month: month,
		Day:   day,
	}, nil
}

func (d Date) IsValid() bool {
	_, err := NewDate(d.Year, d.Month, d.Day)
	return err == nil
}

func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

func (d Date) Compare(other Date) int {
	if d.Year != other.Year {
		if d.Year < other.Year {
			return -1
		}
		return 1
	}

	if d.Month != other.Month {
		if d.Month < other.Month {
			return -1
		}
		return 1
	}

	if d.Day < other.Day {
		return -1
	}

	if d.Day > other.Day {
		return 1
	}

	return 0
}

func (d Date) AddYears(years int) (Date, error) {
	if !d.IsValid() || years < 0 {
		return Date{}, ErrInvalidDate
	}

	year := d.Year + years
	day := d.Day

	if d.Month == 2 && day == 29 && !isLeapYear(year) {
		day = 28
	}

	return NewDate(year, d.Month, day)
}

func (d Date) AgeAt(current Date) (uint16, error) {
	if !d.IsValid() || !current.IsValid() {
		return 0, ErrInvalidDate
	}

	if current.Compare(d) < 0 {
		return 0, ErrBirthDateInFuture
	}

	age := current.Year - d.Year

	if current.Month < d.Month ||
		(current.Month == d.Month && current.Day < d.Day) {
		age--
	}

	return uint16(age), nil
}

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func isLeapYear(year int) bool {
	return year%400 == 0 || (year%4 == 0 && year%100 != 0)
}