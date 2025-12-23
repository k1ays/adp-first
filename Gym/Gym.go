package Gym

import "fmt"

type Member interface {
	Details() string
}

type Basic struct {
	ID   uint64
	Name string
	Fee  float64
}
type Premium struct {
	ID    uint64
	Name  string
	Fee   float64
	Hours int
	Pool  bool
}

func (b Basic) Details() string {
	return fmt.Sprintf("Basic: %s (ID: %d) - $%.0f", b.Name, b.ID, b.Fee)
}
func (p Premium) Details() string {
	return fmt.Sprintf("Premium: %s (ID: %d) - $%.0f, Hours: %d",
		p.Name, p.ID, p.Fee, p.Hours)
}

type Gym struct {
	Members map[uint64]Member
}

func (g *Gym) Add(m Member, id uint64) {
	g.Members[id] = m
}
func (g *Gym) List() {
	for _, m := range g.Members {
		fmt.Println(m.Details())
	}
}

func Run() {
	g := Gym{Members: make(map[uint64]Member)}
	g.Add(Basic{1, "John", 50}, 1)
	g.Add(Premium{2, "Jane", 100, 10, true}, 2)
	g.List()
}
