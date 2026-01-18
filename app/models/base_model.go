package models

type Error struct {
	StatusCode int      `json:"-"`
	Code       string   `json:"code"`
	Message    []string `json:"message"`
}

type Pagination struct {
	Page       int64 `json:"page"`
	Limit      int64 `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"totalPages"`
}

type Response struct {
	StatusCode int         `json:"-"`
	Success    bool        `json:"success"`
	Data       any         `json:"data,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Error      *Error      `json:"error,omitempty"`
}
