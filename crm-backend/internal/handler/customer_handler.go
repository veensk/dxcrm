package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"crm-backend/internal/model"
	"crm-backend/internal/service"
)

type CustomerHandler struct {
	service *service.CustomerService
}

func NewCustomerHandler(s *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: s}
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "success", Data: data})
}

func errorResp(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, Response{Code: 1, Message: msg})
}

func (h *CustomerHandler) Create(c *gin.Context) {
	var req model.Customer
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResp(c, "invalid params")
		return
	}
	res := h.service.Create(&req)
	success(c, res)
}

func (h *CustomerHandler) List(c *gin.Context) {
	list := h.service.List()
	success(c, list)
}

func (h *CustomerHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res, ok := h.service.Get(id)
	if !ok {
		errorResp(c, "not found")
		return
	}
	success(c, res)
}

func (h *CustomerHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req model.Customer
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResp(c, "invalid params")
		return
	}

	res, ok := h.service.Update(id, &req)
	if !ok {
		errorResp(c, "not found")
		return
	}

	success(c, res)
}

func (h *CustomerHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if !h.service.Delete(id) {
		errorResp(c, "not found")
		return
	}

	success(c, true)
}
