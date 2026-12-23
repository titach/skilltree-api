package repository

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	model "github.com/titach/skilltree-api/models"
)
func pathRequest(c *gin.Context) (string, error) {
	var input model.Path

	err := c.ShouldBindJSON(&input)
	if err != nil {
		return "Invalid request", err
	}
	return input.Path, nil
}

func ReadPaths(c *gin.Context, db *pgxpool.Pool) ([]model.Path, error) {
	rows, err := db.Query(c.Request.Context(), "SELECT id, name FROM paths")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	paths := []model.Path{}
	for rows.Next() {
		var path model.Path
		if err := rows.Scan(&path.Id, &path.Path); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return paths, nil
}

func CreatePath(c *gin.Context, db *pgxpool.Pool) (int, string, int) {
	name, err := pathRequest(c)
	if err != nil {
		return 400, name, 0
	}

	var id int
	err = db.QueryRow(c.Request.Context(), "INSERT INTO paths (name) VALUES ($1) RETURNING id", name).Scan(&id)
	if err != nil {
		return 500, "Failed to create learning path", 0
	}
	return 201, "Learning path created successfully", id
}

func UpdatePath(c *gin.Context, db *pgxpool.Pool) (int, string) {
	name, err := pathRequest(c)
	if err != nil {
		return 400, name
	}

	id := c.Param("id")
	
	_, err = db.Exec(c.Request.Context(), "UPDATE paths SET name=$1 where id=$2", name, id)
	if err != nil {
		return 500, "Failed to edit learning path"
	}
	return 200, "Learning path updated successfully"
}

func DeletePath(c *gin.Context, db *pgxpool.Pool) (int, string) {
	id := c.Param("id")

	_, err := db.Exec(c.Request.Context(), "DELETE FROM paths where id=$1", id)
	if err != nil {
		return 500, "Failed to remove learning path"
	}
	return 200, "Learning path deleted successfully"
}