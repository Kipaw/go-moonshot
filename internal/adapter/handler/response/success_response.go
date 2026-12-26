package response

type SuccessAuthResponse struct {
	Meta        Meta   `json:"meta"`
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}

type DefaultSuccessResponse struct {
	Meta       Meta                `json:"meta"`
	Data       any                 `json:"data,omitempty"`
	Pagination *PaginationResponse `json:"pagination,omitempty"`
}
type SuccessCategoryResponse struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	CreatedByName string `json:"created_by_name"`
}

type PaginationResponse struct {
	TotalRecords int `json:"total_records"`
	Page         int `json:"page"`
	PerPage      int `json:"per_page"`
	TotalPages   int `json:"total_pages"`
}

type ContentResponse struct {
	ID           int64    `json:"id"`
	Title        string   `json:"title"`
	Excerpt      string   `json:"excerpt"`
	Description  string   `json:"description"`
	Image        string   `json:"image"`
	Tags         []string `json:"tags"`
	Status       string   `json:"status"`
	CategoryID   int64    `json:"category_id"`
	CategoryName string   `json:"category_name"`
	CreatedByID  int64    `json:"created_by_id"`
	Author       string   `json:"author"`
	CreatedAt    string   `json:"created_at"`
}

type UserResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
