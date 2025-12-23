package Hotel

import "fmt"

type Room struct {
	Number int
	Type   string
	Price  float64
	Booked bool
}

type Hotel struct {
	Rooms map[int]Room
}

func (h *Hotel) AddRoom(num int, t string, price float64) {
	h.Rooms[num] = Room{num, t, price, false}
	fmt.Println("Room added successfully")
}

func (h *Hotel) CheckIn(num int) {
	r, ok := h.Rooms[num]
	if !ok {
		fmt.Println("Room not found")
		return
	}
	if r.Booked {
		fmt.Println("Room is already booked")
		return
	}

	r.Booked = true
	h.Rooms[num] = r
	fmt.Println("Check-in successful")
}

func (h *Hotel) CheckOut(num int) {
	r, ok := h.Rooms[num]
	if !ok {
		fmt.Println("Room not found")
		return
	}
	if !r.Booked {
		fmt.Println("Room is already vacant")
		return
	}

	r.Booked = false
	h.Rooms[num] = r
	fmt.Println("Check-out successful")
}

func (h *Hotel) ListVacant() {
	found := false
	fmt.Println("\nVacant rooms:")
	for _, r := range h.Rooms {
		if !r.Booked {
			fmt.Printf("Room %d | %s | $%.0f\n",
				r.Number, r.Type, r.Price)
			found = true
		}
	}
	if !found {
		fmt.Println("No vacant rooms available")
	}
}

func Run() {
	h := Hotel{Rooms: make(map[int]Room)}
	h.AddRoom(101, "Standard", 100)
	h.AddRoom(102, "Deluxe", 150)

	var c int
	for {
		fmt.Println("\n1. Check In\n2. Check Out\n3. List Vacant\n4. Back")
		fmt.Scan(&c)
		switch c {
		case 1:
			var n int
			fmt.Print("Room number: ")
			fmt.Scan(&n)
			h.CheckIn(n)
		case 2:
			var n int
			fmt.Print("Room number: ")
			fmt.Scan(&n)
			h.CheckOut(n)
		case 3:
			h.ListVacant()
		case 4:
			return
		}
	}
	//1212
}
