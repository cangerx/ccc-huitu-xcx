package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

type QualityHandler struct {
	qualitySvc *service.QualityService
	taskSvc    *service.AITaskService
	enqueuer   *worker.Enqueuer
}

func NewQualityHandler(db *gorm.DB, enqueuer *worker.Enqueuer) *QualityHandler {
	return &QualityHandler{
		qualitySvc: service.NewQualityService(db),
		taskSvc:    service.NewAITaskService(db),
		enqueuer:   enqueuer,
	}
}

type qualityTaskRequest struct {
	SourceAssetID uint   `json:"sourceAssetId" binding:"required"`
	Mode          string `json:"mode" binding:"required"`
	Scene         string `json:"scene"`
}

func (h *QualityHandler) SubmitTask(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req qualityTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	task, err := h.qualitySvc.SubmitTask(service.QualitySubmitInput{
		UserID:        userID,
		SourceAssetID: req.SourceAssetID,
		Mode:          req.Mode,
		Scene:         req.Scene,
	})
	if err != nil {
		h.writeQualityError(c, err, "画质修复任务创建失败")
		return
	}

	if err := h.enqueuer.EnqueueAIGenerate(task.ID); err != nil {
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "任务入队失败: "+err.Error())
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务入队失败，算力已退还"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{"taskId": task.ID, "task": task}))
}

func (h *QualityHandler) GetTasks(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	current, size := paginate(c)
	records, total, err := h.qualitySvc.ListTasks(userID, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取最近任务失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *QualityHandler) GetTask(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的任务ID"))
		return
	}
	task, err := h.qualitySvc.GetTask(userID, uint(taskID))
	if err != nil {
		h.writeQualityError(c, err, "读取任务失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(task))
}

func (h *QualityHandler) writeQualityError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrInvalidQualityMode):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "请选择有效的修复模式"))
	case errors.Is(err, service.ErrInvalidQualityScene):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "请选择有效的修复场景"))
	case errors.Is(err, service.ErrInvalidSourceAsset):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "源文件不存在或无权访问"))
	case errors.Is(err, service.ErrInsufficientPoints):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "算力余额不足"))
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务不存在"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}
