package model

type Path struct {
	Id   int    `json:"id"`
	Path string `json:"name" binding:"required,max=150"`
}
