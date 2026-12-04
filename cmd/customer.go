package main

import (
	"Pizza-tracker/internal/models"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CustomerData struct {
	Ttitle   string
	Order    models.Order
	Statuses []string
}

type OrderFormData struct {
	PizzaTypes []string
	PizzaSizes []string
}

type OrderRequest struct {
	Name         string   `form:"name" binding:"required,min=2,max=100"`
	Phone        string   `form:"phone" binding:"required,min=10,max=20"`
	Address      string   `form:"address" binding:"required,min=5,max=200"`
	Sizes        []string `form:"sizes" binding:"required,min=1,dive,valid_pizza_size"`
	PizzaTypes   []string `form:"pizza" binding:"required,min=1,dive,valid_pizza_type"`
	Instructions []string `form:"instructions" binding:"dive,max=200"`
}

func (h *Handler) ServeNewOrderForm(c *gin.Context) {
	c.HTML(http.StatusOK, "order.tmpl", OrderFormData{
		PizzaTypes: models.PizzaTypes,
		PizzaSizes: models.PizzaSizes,
	})
}

func (h *Handler) HandlerNewOrderPost(c *gin.Context) {
	var form OrderRequest

	fmt.Printf("forum: %+v\n", form)
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if len(form.Sizes) != len(form.PizzaTypes) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Pizza types and sizes must match",
		})
		return
	}

	orderItems := make([]models.OrderItem, len(form.Sizes))

	for i := range orderItems {
		instructions := ""

		if i < len(form.Instructions) {
			instructions = form.Instructions[i]
		}

		orderItems[i] = models.OrderItem{
			Size:         form.Sizes[i],
			Pizza:        form.PizzaTypes[i],
			Instructions: instructions,
		}
	}

	order := models.Order{
		CustomerName: form.Name,
		Phone:        form.Phone,
		Address:      form.Address,
		Status:       models.OrderStatuses[0],
		Items:        orderItems,
	}

	if err := h.orders.CreateOrder(&order); err != nil {
		slog.Error("Failed to create order", "error", err)
		c.String(http.StatusInternalServerError, "Something went wrong")
		return
	}

	slog.Info(
		"Order created",
		"orderId", order.ID,
		"customer", order.CustomerName,
	)
	h.notificationManager.Notify("admin:new_orders", order.ID)

	c.Redirect(http.StatusSeeOther, "/customer/"+order.ID)
}

func (h *Handler) serveCustomer(c *gin.Context) {
	orderID := c.Param("id")

	if orderID == "" {
		c.String(http.StatusBadRequest, "Order ID is required")
		return
	}

	order, err := h.orders.GetOrder(orderID)

	if err != nil {
		c.String(http.StatusNotFound, "Order not found")
		return
	}

	c.HTML(http.StatusOK, "customer.tmpl", CustomerData{
		Ttitle:   "Pizza Order Status " + orderID,
		Order:    *order,
		Statuses: models.OrderStatuses,
	})
}
