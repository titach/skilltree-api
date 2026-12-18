package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func UpdateProgressSkill(r *gin.Engine, db *pgxpool.Pool) {
	r.PATCH("/skills/:id/progress", func(ctx *gin.Context) {
		// todo
	})
}
