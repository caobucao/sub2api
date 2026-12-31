package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type LotteryHandler struct {
	service *service.LotteryService
}

func NewLotteryHandler(lottery *service.LotteryService) *LotteryHandler {
	return &LotteryHandler{service: lottery}
}

func (h *LotteryHandler) ListActivities(c *gin.Context) {
	page, size := response.ParsePagination(c)
	items, total, err := h.service.ListActivities(c.Request.Context(), page, size)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Paginated(c, items, total, page, size)
}

func (h *LotteryHandler) GetActivity(c *gin.Context) {
	activityID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.service.GetActivity(c.Request.Context(), activityID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *LotteryHandler) CreateActivity(c *gin.Context) {
	var req service.LotteryActivityInput
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid activity")
		return
	}
	item, err := h.service.CreateActivity(c.Request.Context(), req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Created(c, item)
}

func (h *LotteryHandler) UpdateActivity(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req service.LotteryActivityInput
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid activity")
		return
	}
	item, err := h.service.UpdateActivity(c.Request.Context(), id, req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *LotteryHandler) SetActivityStatus(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid activity status")
		return
	}
	item, err := h.service.SetActivityStatus(c.Request.Context(), id, req.Status)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *LotteryHandler) CreatePrize(c *gin.Context) {
	activityID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req service.LotteryPrizeInput
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid prize")
		return
	}
	prize, err := h.service.CreatePrize(c.Request.Context(), activityID, req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Created(c, prize)
}

func (h *LotteryHandler) UpdatePrize(c *gin.Context) {
	activityID, prizeID, ok := lotteryPrizeIDs(c)
	if !ok {
		return
	}
	var req service.LotteryPrizeInput
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid prize")
		return
	}
	prize, err := h.service.UpdatePrize(c.Request.Context(), activityID, prizeID, req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, prize)
}

func (h *LotteryHandler) ListDraws(c *gin.Context) {
	activityID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var userID *int64
	if raw, exists := c.GetQuery("user_id"); exists {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		userID = &id
	}
	page, size := response.ParsePagination(c)
	items, total, err := h.service.ListDraws(c.Request.Context(), activityID, userID, page, size)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Paginated(c, items, total, page, size)
}

func lotteryPrizeIDs(c *gin.Context) (int64, int64, bool) {
	activityID, ok := parseIDParam(c, "id")
	if !ok {
		return 0, 0, false
	}
	prizeID, ok := parseIDParam(c, "prize_id")
	return activityID, prizeID, ok
}
