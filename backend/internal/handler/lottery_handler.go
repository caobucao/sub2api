package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type LotteryHandler struct {
	service *service.LotteryService
}

func NewLotteryHandler(lottery *service.LotteryService) *LotteryHandler {
	return &LotteryHandler{service: lottery}
}

func (h *LotteryHandler) CurrentEntry(c *gin.Context) {
	entry, err := h.service.GetCurrentEntry(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, entry)
}

func (h *LotteryHandler) State(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	state, err := h.service.GetUserState(c.Request.Context(), c.Param("slug"), subject.UserID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, state)
}

func (h *LotteryHandler) Draw(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	draw, err := h.service.Draw(c.Request.Context(), c.Param("slug"), subject.UserID, c.GetHeader("Idempotency-Key"))
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, draw)
}

func (h *LotteryHandler) History(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, size := response.ParsePagination(c)
	draws, total, err := h.service.ListUserDraws(c.Request.Context(), c.Param("slug"), subject.UserID, page, size)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Paginated(c, draws, total, page, size)
}
