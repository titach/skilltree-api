package model

type Skill struct {
	Id     int    `json:"id"`
	Skill  string `json:"name" binding:"required,max=150"`
	Progress int    `json:"progress"`
}

type SkillUpdate struct {
	Name string `json:"old_name" binding:"required,max=150"`
	New string `json:"new_name" binding:"required,max=150"`
}

type SkillDelete struct {
	Name string `json:"name" binding:"required,max=150"`
}