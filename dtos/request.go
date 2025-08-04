package dtos

type CreateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Token    string `json:"token,omitempty"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type GetUsersRequest struct {
	Token string `json:"token"`
}

type CreateBlogRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Token   string `json:"token"`
}