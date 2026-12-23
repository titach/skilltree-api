package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/titach/skilltree-api/repository"
)

func GetLearningPaths(r *gin.Engine, db *pgxpool.Pool) {
	r.GET("/paths", func(ctx *gin.Context) {
		paths, err := repository.ReadPaths(ctx, db)
		if err != nil {
			ctx.JSON(500, gin.H{
				"error": "Failed to load learning paths",
			})
		} else {
			ctx.JSON(200, paths)
		}
	})
}

func BuildLearningPath(r *gin.Engine, db *pgxpool.Pool) {
	r.POST("/paths", func(ctx *gin.Context) {
		status, msg, id := repository.CreatePath(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
			"id":      id,
		})
	})
}

func EditLearningPath(r *gin.Engine, db *pgxpool.Pool)  {
	r.PUT("paths/:id", func(ctx *gin.Context) {
		status, msg := repository.UpdatePath(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
		})
	})
}

func RemoveLearningPath(r *gin.Engine, db *pgxpool.Pool)  {
	r.DELETE("paths/:id", func(ctx *gin.Context) {
		status, msg := repository.DeletePath(ctx, db)
		ctx.JSON(status, gin.H{
			"message": msg,
		})
	})
}