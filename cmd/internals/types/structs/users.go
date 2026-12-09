package structs

type LoginCredentials struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

type JwtClaims struct{
	Email   string
	Exp 	int
	Id 		int
}