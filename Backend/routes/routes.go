package routes

import (
	"github.com/AlexTsandas/Trialog/Backend/handlers"
	"github.com/AlexTsandas/Trialog/Backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(app *gin.Engine) {
	app.GET("/test", middleware.RequireAuth, handlers.GetTest)
	app.POST("/auth/signup", handlers.SignUp)
	app.POST("/auth/login", handlers.SignIn)
	app.POST("/auth/refresh", handlers.Refresh)
	app.POST("/auth/logout", handlers.Logout)
	app.POST("/auth/verify-email", handlers.VerifyEmail)
	app.POST("/auth/forgot-password", handlers.ForgotPassword)
	app.POST("/auth/verify-password-reset", handlers.VerifyPasswordReset)
	app.POST("/auth/reset-password", handlers.ResetPassword)
	app.GET("/auth/google/start", handlers.StartGoogleSignIn)
	app.GET("/auth/google/callback", handlers.GoogleCallback)
	app.POST("/auth/google/complete", handlers.CompleteGoogleSignUp)
	app.GET("/auth/github/start", handlers.StartGitHubSignIn)
	app.GET("/auth/github/callback", handlers.GitHubCallback)
	app.POST("/auth/github/complete", handlers.CompleteGitHubSignUp)
}
