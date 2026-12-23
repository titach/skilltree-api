package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/titach/skilltree-api/repository"
)

func EditProgressSkill(r *gin.Engine, db *pgxpool.Pool) {
	r.PATCH("/skills/:id/progress", func(ctx *gin.Context) {
		status, msg := repository.UpdateProgress(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
		})
	})
}
