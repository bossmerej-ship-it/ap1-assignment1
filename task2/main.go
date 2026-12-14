package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id     string
	title  string
	Author string
	Pages  int
}

func (b Book) ID() string    { return b.id }
func (b Book) Title() string { return b.title }
func (b Book) LoanDays() int { return 21 }
func (b Book) String() string {
	return fmt.Sprintf("Book %s %q", b.id, b.title)
}

type Magazine struct {
	id    string
	title string
	Issue int
}

func (m Magazine) ID() string    { return m.id }
func (m Magazine) Title() string { return m.title }
func (m Magazine) LoanDays() int { return 7 }
func (m Magazine) String() string {
	return fmt.Sprintf("Magazine %s %q", m.id, m.title)
}

type DVD struct {
	id      string
	title   string
	Minutes int
}

func (d DVD) ID() string    { return d.id }
func (d DVD) Title() string { return d.title }
func (d DVD) LoanDays() int { return 3 }
func (d DVD) String() string {
	return fmt.Sprintf("DVD %s %q", d.id, d.title)
}

type ByTitle []Item

func (a ByTitle) Len() int      { return len(a) }
func (a ByTitle) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a ByTitle) Less(i, j int) bool {
	return strings.ToLower(a[i].Title()) < strings.ToLower(a[j].Title())
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("%-4s %-22s by %s, %d pages", v.ID(), v.Title(), v.Author, v.Pages)
	case Magazine:
		return fmt.Sprintf("%-4s %-22s issue %d", v.ID(), v.Title(), v.Issue)
	case DVD:
		return fmt.Sprintf("%-4s %-22s %d min", v.ID(), v.Title(), v.Minutes)
	default:
		return fmt.Sprintf("%s %s", it.ID(), it.Title())
	}
}

func main() {
	items := []Item{
		Magazine{id: "M-3", title: "Algorithms Today", Issue: 7},
		Magazine{id: "M-7", title: "Go Monthly", Issue: 42},
		DVD{id: "D-1", title: "Gophers in Space", Minutes: 95},
		Book{id: "B-1", title: "The Gopher's Handbook", Author: "A. Gopher", Pages: 320},
		Book{id: "B-2", title: "web Apis with Gin", Author: "B. Coder", Pages: 280},
	}

	sort.Sort(ByTitle(items))

	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)

	for _, it := range items {
		due := DueDate(it, borrowed)
		fmt.Printf("%-52s due %s\n", Describe(it), due.Format("02 Jan 2006"))
	}

	fmt.Println(items[0])
	fmt.Println(items[2])
}