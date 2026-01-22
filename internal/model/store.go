package model

type Store struct {
	ID     int    `json:"store_id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}
