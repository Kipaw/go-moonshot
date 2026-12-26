package entity

type Page struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalData  int `json:"total_data"`
	TotalPages int `json:"total_pages"`
}
