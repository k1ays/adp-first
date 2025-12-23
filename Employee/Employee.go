package Employee

import "fmt"

type Employee interface {
	Salary() float64
	Bonus() float64
}

type FullTime struct {
	Monthly,
	Rate float64
}
type PartTime struct {
	Hourly float64
	Hours  int
}
type Contractor struct {
	Rate     float64
	Projects int
}
type Intern struct {
	Daily float64
	Days  int
}

func (f FullTime) Salary() float64 { return f.Monthly }
func (f FullTime) Bonus() float64  { return f.Monthly * f.Rate }
func (p PartTime) Salary() float64 { return p.Hourly * float64(p.Hours) }
func (p PartTime) Bonus() float64 {
	if p.Hours > 80 {
		return 100
	}
	return 0
}
func (c Contractor) Salary() float64 { return c.Rate * float64(c.Projects) }
func (c Contractor) Bonus() float64 {
	if c.Projects >= 3 {
		return 500
	}
	return 0
}
func (i Intern) Salary() float64 { return i.Daily * float64(i.Days) }
func (i Intern) Bonus() float64 {
	if i.Days > 20 {
		return i.Daily * 5
	}
	return 0
}

func Run() {
	emps := []Employee{
		FullTime{5000, 0.1},
		PartTime{25, 100},
		Contractor{1000, 4},
		Intern{50, 25},
	}

	for i, e := range emps {
		fmt.Printf("Emp %d: Salary $%.0f, Bonus $%.0f\n",
			i+1, e.Salary(), e.Bonus())
	}
}
