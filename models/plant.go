package models

type Plant struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Location   string  `json:"location"`
	CapacityMW float64 `json:"capacity_mw"`
	OutputMW   float64 `json:"output_mw"`
}
