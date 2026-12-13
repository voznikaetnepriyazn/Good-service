package good

import (
	//"time"

	"github.com/google/uuid"
)

type Good struct {
	Id     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Price  float64   `json:"price"`
	Brand  string    `json:"brand"`
	Type   string    `json:"type"`
	Stock  int       `json:"stock"`
	Images []string  `json:"images"`
}
