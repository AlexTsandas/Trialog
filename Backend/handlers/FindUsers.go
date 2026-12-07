package handlers

import (
	"net/http"

	"github.com/AlexTsandas/Trialog/Backend/config"
	"github.com/gin-gonic/gin"
)

func FindUsers(c *gin.Context) {
	type SearchUsername struct {
		Username string `json:"username"`
	}
	var search SearchUsername

	if err := c.ShouldBindJSON(&search); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signup input"})
		return
	}
	ctx := c.Request.Context()
	CheckUser := search.Username

	tx, err := config.DB.Begin(ctx)
	if err != nil {

	}
	defer tx.Rollback(ctx)
	var username string

	err = tx.QueryRow(ctx,
		`SELECT username
		 FROM users
		 WHERE username = $1
		 FOR UPDATE`,
		CheckUser,
	).Scan(&username)

}
