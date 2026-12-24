package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/titach/skilltree-api/repository"
)

func GetSkills(r *gin.Engine, db *pgxpool.Pool) {
	r.GET("/paths/:id/skills", func(ctx *gin.Context) {
		skills, err := repository.ReadSkills(ctx, db)
		if err != nil {
			ctx.JSON(500, gin.H{
				"error": "Failed to load learning paths",
			})
		} else {
			ctx.JSON(200, skills)
		}
	})
}

func BuildSkills(r *gin.Engine, db *pgxpool.Pool) {
	r.POST("paths/:id/skills", func(ctx *gin.Context) {
		status, msg := repository.CreateSkills(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
		})
	})
}

func EditSkill(r *gin.Engine, db *pgxpool.Pool) {
	r.PUT("paths/:id/skills", func(ctx *gin.Context) {
		status, msg := repository.UpdateSkill(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
		})
	})
}

func RemoveSkill(r *gin.Engine, db *pgxpool.Pool)  {
	r.DELETE("paths/:id/skills", func(ctx *gin.Context) {
		status, msg := repository.DeleteSkill(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
		})
	})
}