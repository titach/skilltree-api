package repository

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	model "github.com/titach/skilltree-api/models"
)

func skillsRequest(c *gin.Context) (any, error) {
	var input []model.Skill
	
	err := c.ShouldBindJSON(&input)
	if err != nil {
		return "Invalid request", err
	}
	return input, nil
}

func skillUpdateRequest(c *gin.Context) (model.SkillUpdate, error) {
	var input model.SkillUpdate
	
	err := c.ShouldBindJSON(&input)
	if err != nil {
		return input, err
	}
	return input, nil
}

func skillDeleteRequest(c *gin.Context) (model.SkillDelete, error) {
	var input model.SkillDelete
	
	err := c.ShouldBindJSON(&input)
	if err != nil {
		return input, err
	}
	return input, nil
}

func ReadSkills(c *gin.Context, db *pgxpool.Pool) ([]model.Skill, error) {
	id := c.Param("id")
	rows, err := db.Query(c.Request.Context(), "SELECT path_id, name, progress FROM skills WHERE path_id=($1)", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skills := []model.Skill{}
	for rows.Next() {
		var skill model.Skill
		if err := rows.Scan(&skill.Id, &skill.Skill, &skill.Progress); err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return skills, nil
}

func CreateSkills(c *gin.Context, db *pgxpool.Pool) (int, any) {
	id := c.Param("id")
	skills, err := skillsRequest(c)
	if err != nil {
		return 400, skills
	}

	var addSkill []string
	for _, skill := range skills.([]model.Skill) {
		addSkill = append(addSkill, skill.Skill)
	}

	_, err = db.Exec(c.Request.Context(),
		"INSERT INTO skills (path_id, name) SELECT $1, unnest($2::text[])",
		id, addSkill)
	if err != nil {
		return 500, "Failed to add skills"
	}
	return 201, "Skills added successfully"
}

func UpdateSkill(c *gin.Context, db *pgxpool.Pool) (int, string) {
	id := c.Param("id")
	skill, err := skillUpdateRequest(c)
	if err != nil {
		return 400, "Invalid request"
	}

	_, err = db.Exec(c.Request.Context(), 
	"UPDATE skills SET name=$1 where path_id=$2 and name=$3", 
	skill.New, id, skill.Name)
	if err != nil {
		return 500, "Failed to edit skill"
	}
	return 200, "Skill updated successfully"
}

func DeleteSkill(c *gin.Context, db *pgxpool.Pool) (int, string) {
	id := c.Param("id")
	skill, err := skillDeleteRequest(c)
	if err != nil {
		return 400, "Invalid request"
	}

	_, err = db.Exec(c.Request.Context(), 
	"DELETE FROM skills where path_id=$1 and name=$2", 
	id, skill.Name)
	if err != nil {
		return 500, "Failed to remove skill"
	}
	return 200, "Skill deleted successfully"
}