package request

type ContentRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=200"`
	Excerpt     string `json:"excerpt" validate:"required,max=250"`
	Description string `json:"description" validate:"required"`
	Image       string `json:"image"`
	Tags        string `json:"tags"` // dipisah koma: "go,backend,api"
	Status      string `json:"status" validate:"required,oneof=draft published"`
	CategoryID  int64  `json:"category_id" validate:"required,gt=0"`
}
