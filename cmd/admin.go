package main

import (
	"Pizza-tracker/internal/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginData struct {
	Error string
}

type AdminDashboardData struct {
	Orders   []models.Order
	Statuses []string
	Username string
}

func (h *Handler) HandlerLoginGet(c *gin.Context) {
	c.HTML(http.StatusOK, "login.tmpl", LoginData{})
}

func (h *Handler) HandlerLoginPost(c *gin.Context) {
	var form struct {
		Username string `form:"username" binding:"required,min=3,max=50"`
		Password string `form:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBind(&form); err != nil {
		c.HTML(http.StatusBadRequest, "login.tmpl", LoginData{
			Error: "Invalid input: " + err.Error(),
		})
		return
	}

	user, err := h.users.AuthenticateUser(form.Username, form.Password)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.tmpl", LoginData{
			Error: "Invalid credentials",
		})
		return
	}

	if err := SetSessionValue(c, "userID", fmt.Sprintf("%v", user.ID)); err != nil {
		c.String(http.StatusInternalServerError, "Failed to save session")
		return
	}

	if err := SetSessionValue(c, "username", user.Username); err != nil {
		c.String(http.StatusInternalServerError, "Failed to save session")
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func (h *Handler) HandlerLogout(c *gin.Context) {
	if err := ClearSession(c); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusSeeOther, "/login")
}

func (h *Handler) ServeAdminDashboard(c *gin.Context) {
	orders, err := h.orders.GetAllOrders()
	if err != nil {
		c.String(http.StatusInternalServerError, "Error fetching orders")
		return
	}

	username := GetSessionString(c, "username")

	c.HTML(http.StatusOK, "admin.tmpl", AdminDashboardData{
		Orders:   orders,
		Statuses: models.OrderStatuses,
		Username: username,
	})
}

func (h *Handler) HandlerOrderPut(c *gin.Context) {
	orderID := c.Param("id")
	newStatus := c.PostForm("status")

	if err := h.orders.UpdateOrderStatus(orderID, newStatus); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func (h *Handler) HandlerOrderDelete(c *gin.Context) {
	orderID := c.Param("id")

	if err := h.orders.DeleteOrder(orderID); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}
