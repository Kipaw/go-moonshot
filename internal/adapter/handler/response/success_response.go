package response

type SuccessAuthResponse struct {
	Meta        Meta   `json:"meta"`
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}

type DefaultSuccessResponse struct {
	Meta Meta `json:"meta"`
	Data any  `json:"data,omitempty"`
}

type SuccessCategoryResponse struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	CreatedByName string `json:"created_by_name"`
}
