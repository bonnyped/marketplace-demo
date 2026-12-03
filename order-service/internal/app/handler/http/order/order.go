package horder

import (
	"net/http"

	"github.com/bonnyped/order-service/internal/app/entity"
	rhandler "github.com/bonnyped/order-service/internal/app/handler/http"
	"github.com/bonnyped/order-service/internal/app/service"
	"github.com/bonnyped/order-service/internal/pkg/http/httph"
	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
)

type handler struct {
	srv service.Order
}

func NewHandler(srv service.Order) rhandler.Order {
	return &handler{srv: srv}
}

func (h *handler) Create(c *gin.Context) {
	var req entity.RequestOrderCreate

	if err := c.ShouldBindJSON(&req); err != nil {
		httph.HandleError(c.Writer, c.Request, entity.ErrIncorrectParameters)
		return
	}

	order, err := h.srv.Create(c.Request.Context(), req)
	if err != nil {
		httph.HandleError(c.Writer, c.Request, err)
		return
	}

	items := convertOrderItems(order.Items)

	resp := entity.ResponseOrderCreate{
		GUID:          order.GUID,
		UserGUID:      order.UserGUID,
		TotalPrice:    order.TotalPrice,
		DeliveryPrice: order.DeliveryPrice,
		Currency:      order.Currency,
		Status:        order.Status,
		CreatedAt:     order.CreatedAt,
		Items:         items,
	}

	httph.SendJSON(c.Writer, http.StatusCreated, resp)
}

func (h *handler) GetByGUID(c *gin.Context) {
	var (
		err  error
		resp entity.ResponseOrderGet
	)

	guid, err := uuid.FromString(c.Param("guid"))
	if err != nil {
		httph.HandleError(c.Writer, c.Request, entity.ErrIncorrectParameters)
		return
	}

	order, err := h.srv.GetByGUID(c.Request.Context(), guid)
	if err != nil {
		httph.HandleError(c.Writer, c.Request, err)
		return
	}

	items := convertOrderItems(order.Items)

	resp = entity.ResponseOrderGet{
		GUID:          order.GUID,
		UserGUID:      order.UserGUID,
		Currency:      order.Currency,
		TotalPrice:    order.TotalPrice,
		DeliveryPrice: order.DeliveryPrice,
		Status:        order.Status,
		UpdatedAt:     order.UpdatedAt,
		CreatedAt:     order.CreatedAt,
		Items:         items,
	}

	httph.SendJSON(c.Writer, http.StatusOK, resp)
}

func (h *handler) Update(c *gin.Context) {
	var (
		err  error
		req  entity.RequestOrderUpdate
		resp entity.ResponseOrderUpdate
	)

	if err = c.ShouldBindJSON(&req); err != nil {
		httph.HandleError(c.Writer, c.Request, entity.ErrIncorrectParameters)
		return
	}

	guid, err := uuid.FromString(c.Param("guid"))
	if err != nil {
		httph.HandleError(c.Writer, c.Request, entity.ErrIncorrectParameters)
		return
	}

	order, err := h.srv.Update(c.Request.Context(), guid, req)
	if err != nil {
		httph.HandleError(c.Writer, c.Request, err)
		return
	}

	resp = entity.ResponseOrderUpdate{
		DeliveryPrice: order.DeliveryPrice,
		Status:        order.Status,
		UpdatedAt:     order.UpdatedAt,
	}

	httph.SendJSON(c.Writer, http.StatusOK, resp)
}

func (h *handler) Delete(c *gin.Context) {
	var err error

	guid, err := uuid.FromString(c.Param("guid"))
	if err != nil {
		httph.HandleError(c.Writer, c.Request, entity.ErrIncorrectParameters)
		return
	}

	if err = h.srv.Delete(c.Request.Context(), guid); err != nil {
		httph.HandleError(c.Writer, c.Request, err)
		return
	}

	httph.SendEmpty(c.Writer, http.StatusOK)
}

func (h *handler) List(c *gin.Context) {
	var (
		err    error
		req    = entity.RequestOrderList{}
		orders []entity.Order
	)

	if c.Request.ContentLength != 0 {
		if err = c.ShouldBindJSON(&req); err != nil {
			httph.HandleError(c.Writer, c.Request, entity.ErrIncorrectParameters)
			return
		}
	}

	if orders, err = h.srv.List(c.Request.Context(), req); err != nil {
		httph.HandleError(c.Writer, c.Request, err)
		return
	}

	resp := entity.ResponseOrderList{
		Data: make([]entity.ResponseOrderListItem, len(orders)),
	}

	for idx, order := range orders {
		resp.Data[idx] = entity.ResponseOrderListItem{
			TotalPrice: order.TotalPrice,
			Currency:   order.Currency,
			Status:     order.Status,
			UserGUID:   order.UserGUID,
			OrderGUID:  order.GUID,
			UpdatedAt:  order.UpdatedAt,
			CreatedAt:  order.CreatedAt,
		}
	}

	httph.SendJSON(c.Writer, http.StatusOK, resp)
}

func convertOrderItems(orderItems []entity.OrderItem) []entity.ResponseOrderItem {
	items := make([]entity.ResponseOrderItem, len(orderItems))

	for idx, orderItem := range orderItems {
		items[idx] = entity.ResponseOrderItem{
			GUID:        orderItem.GUID,
			ProductGUID: orderItem.ProductGUID,
			Quantity:    orderItem.Quantity,
			UnitPrice:   orderItem.UnitPrice,
		}
	}

	return items
}
