package repository

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	model "github.com/titach/skilltree-api/models"
)

func progressRequest(c *gin.Context) (model.Skill, error) {
	var input model.Skill

	err := c.ShouldBindJSON(&input)
	if err != nil {
		return input, err
	}
	return input, nil
}

func UpdateProgress(c *gin.Context, db *pgxpool.Pool) (int, string) {
	id := c.Param("id")
	progress, err := progressRequest(c)
	if err != nil {
		return 400, "Invalid request"
	}
	_, err = db.Exec(c.Request.Context(), 
	"UPDATE skills SET progress=$1 where path_id=$2 and name=$3", 
	progress.Progress, id, progress.Skill)
	if err != nil {
		return 500, "Failed to edit progress"
	}
	return 200, "Progress updated successfully"
}