package main

import (
	"fmt"
	"time"
)

type Bin struct {
	ID        string
	Private   bool
	CreatedAt time.Time
	Name      string
}

// BinList — список бинов
type BinList struct {
	Items []Bin
}

// NewBin — создаёт бин
func NewBin(id, name string, private bool, createdAt time.Time) Bin {
	return Bin{
		ID:        id,
		Private:   private,
		CreatedAt: createdAt,
		Name:      name,
	}
}

// NewBinList — создаёт пустой список
func NewBinList() BinList {
	return BinList{}
}

func main() {
	bin := NewBin("1", "Моя корзина", false, time.Now())
	fmt.Println(bin)

	list := NewBinList()
	fmt.Println(list)
}
