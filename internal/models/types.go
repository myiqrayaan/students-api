package models

type Student struct {
	Id    int    `json:"id" validate:"required"`
	Name  string `json:"name" validate:"required,min=3,max=10"`
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age" validate:"required,lte=100,gte=18"`
}
