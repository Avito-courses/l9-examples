package model

type Order struct {
	ID     int    `json:"id"`
	Pizza  string `json:"pizza"`
	Status string `json:"status"`
}
