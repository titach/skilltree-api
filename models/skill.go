package model

type Skill struct {
	Id     int    `json:"id"`
	Skill  string `json:"name" binding:"required,max=150"`
	Progress int    `json:"progress"`
}
