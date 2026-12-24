package routes

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/titach/skilltree-api/handlers"
)

func Routes(db *pgxpool.Pool) {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{os.Getenv("FRONTEND_ORIGIN")},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))
	handlers.GetLearningPaths(r, db)
	handlers.BuildLearningPath(r, db)
	handlers.EditLearningPath(r, db)
	handlers.RemoveLearningPath(r, db)

	handlers.GetSkills(r, db)
	handlers.BuildSkills(r, db)
	handlers.EditSkill(r, db)
	handlers.RemoveSkill(r, db)

	handlers.EditProgressSkill(r, db)

	r.Run()
}
