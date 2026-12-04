package main

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func setupRoutes(router *gin.Engine, h *Handler, store sessions.Store) {
	router.Use(sessions.Sessions("pizza-tracker", store))
	router.GET("/", h.ServeNewOrderForm)
	router.POST("/new-order", h.HandlerNewOrderPost)
	router.GET("/customer/:id", h.serveCustomer)
	router.GET("/notifications", h.notificationHandler)

	router.GET("/login", h.HandlerLoginGet)
	router.POST("/login", h.HandlerLoginPost)
	router.POST("/logout", h.HandlerLogout)

	admin := router.Group("/admin")
	admin.Use(h.AuthMiddleware())
	{
		admin.GET("", h.ServeAdminDashboard)
		admin.GET("/notifications", h.adminNotificationHandler)
		admin.POST("/order/:id/update", h.HandlerOrderPut)
		admin.POST("/order/:id/delete", h.HandlerOrderDelete)
	}

	router.Static("/static", "./templates/static")
}
