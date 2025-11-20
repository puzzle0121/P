package handlers

import (
	"points-system/database"
	"points-system/models"
	"points-system/utils"
	"time"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	db *database.DB
}

func NewTaskHandler(db *database.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "无效的请求参数")
		return
	}

	userID, _ := c.Get("userID")
	task := &models.Task{
		ID:          database.GenerateID(),
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		TaskType:    req.TaskType,
		Points:      req.Points,
		CreatedBy:   userID.(string),
		CreatedAt:   time.Now(),
		Deadline:    req.Deadline,
		Status:      models.TaskStatusAvailable,
	}

	if err := h.db.CreateTask(task); err != nil {
		utils.InternalError(c, "任务创建失败")
		return
	}

	utils.SuccessWithMessage(c, "任务创建成功", gin.H{
		"task_id": task.ID,
	})
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	taskID := c.Param("id")
	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "无效的请求参数")
		return
	}

	task, err := h.db.GetTaskByID(taskID)
	if err != nil {
		utils.NotFound(c, "任务不存在")
		return
	}

	// 更新任务信息
	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.Content != "" {
		task.Content = req.Content
	}
	if req.TaskType != "" {
		task.TaskType = req.TaskType
	}
	if req.Points > 0 {
		task.Points = req.Points
	}
	if !req.Deadline.IsZero() {
		task.Deadline = req.Deadline
	}

	if err := h.db.UpdateTask(task); err != nil {
		utils.InternalError(c, "任务更新失败")
		return
	}

	utils.SuccessWithMessage(c, "任务更新成功", task)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	taskID := c.Param("id")

	if err := h.db.DeleteTask(taskID); err != nil {
		utils.Error(c, err.Error())
		return
	}

	utils.Success(c, "任务删除成功")
}

func (h *TaskHandler) GetTask(c *gin.Context) {
	taskID := c.Param("id")

	task, err := h.db.GetTaskByID(taskID)
	if err != nil {
		utils.NotFound(c, "任务不存在")
		return
	}

	utils.Success(c, task)
}

func (h *TaskHandler) SearchTasks(c *gin.Context) {
	criteria := make(map[string]interface{})

	if title := c.Query("title"); title != "" {
		criteria["title"] = title
	}
	if taskType := c.Query("task_type"); taskType != "" {
		criteria["task_type"] = taskType
	}
	if status := c.Query("status"); status != "" {
		criteria["status"] = status
	}

	tasks, err := h.db.SearchTasks(criteria)
	if err != nil {
		utils.InternalError(c, "查询任务失败")
		return
	}

	utils.Success(c, tasks)
}

func (h *TaskHandler) TakeTask(c *gin.Context) {
	taskID := c.Param("id")
	userID, _ := c.Get("userID")

	task, err := h.db.GetTaskByID(taskID)
	if err != nil {
		utils.NotFound(c, "任务不存在")
		return
	}

	if task.Status != models.TaskStatusAvailable {
		utils.Error(c, "任务不可领取")
		return
	}

	if err := h.db.TakeTask(taskID, userID.(string)); err != nil {
		utils.Error(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "任务领取成功", gin.H{
		"task_id":     taskID,
		"taken_by":    userID,
		"taken_at":    time.Now(),
		"task_status": "taken",
	})
}

func (h *TaskHandler) SubmitTask(c *gin.Context) {
	var req models.SubmitTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "无效的请求参数")
		return
	}

	userID, _ := c.Get("userID")

	task, err := h.db.GetTaskByID(req.TaskID)
	if err != nil {
		utils.NotFound(c, "任务不存在")
		return
	}

	if task.TakenBy == nil || *task.TakenBy != userID.(string) {
		utils.Error(c, "您未领取此任务")
		return
	}

	if task.Status != models.TaskStatusTaken {
		utils.Error(c, "任务状态不允许提交")
		return
	}

	if err := h.db.SubmitTask(req.TaskID, userID.(string), req.Content); err != nil {
		utils.Error(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "任务提交成功", gin.H{
		"task_id":      req.TaskID,
		"submitted_at": time.Now(),
		"task_status":  "submitted",
	})
}

func (h *TaskHandler) ReviewTask(c *gin.Context) {
	var req models.ReviewTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "无效的请求参数")
		return
	}

	reviewerID, _ := c.Get("userID")

	task, err := h.db.GetTaskByID(req.TaskID)
	if err != nil {
		utils.NotFound(c, "任务不存在")
		return
	}

	if task.Status != models.TaskStatusSubmitted {
		utils.Error(c, "任务状态不允许审核")
		return
	}

	if err := h.db.ReviewTask(req.TaskID, reviewerID.(string), req.Pass); err != nil {
		utils.Error(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "任务审核完成", gin.H{
		"task_id":     req.TaskID,
		"reviewed_by": reviewerID,
		"reviewed_at": time.Now(),
		"result":      req.Pass,
		"task_status": "approved",
	})
}
