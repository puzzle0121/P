package main

import (
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// 用户类型
type UserType string

const (
	UserTypeAdmin  UserType = "admin"
	UserTypeNormal UserType = "normal"
)

// 任务状态
type TaskStatus string

const (
	TaskStatusAvailable TaskStatus = "available"
	TaskStatusTaken     TaskStatus = "taken"
	TaskStatusSubmitted TaskStatus = "submitted"
	TaskStatusApproved  TaskStatus = "approved"
	TaskStatusRejected  TaskStatus = "rejected"
)

// 数据结构
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Email     string    `json:"email"`
	UserType  UserType  `json:"user_type"`
	Points    int       `json:"points"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Content          string     `json:"content"`
	TaskType         string     `json:"task_type"`
	Points           int        `json:"points"`
	CreatedBy        string     `json:"created_by"`
	CreatedAt        time.Time  `json:"created_at"`
	Deadline         time.Time  `json:"deadline"`
	Status           TaskStatus `json:"status"`
	TakenBy          *string    `json:"taken_by,omitempty"`
	TakenAt          *time.Time `json:"taken_at,omitempty"`
	SubmittedAt      *time.Time `json:"submitted_at,omitempty"`
	SubmittedContent *string    `json:"submitted_content,omitempty"`
	ReviewedBy       *string    `json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty"`
}

type PointsRecord struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	TaskID    string    `json:"task_id"`
	Points    int       `json:"points"`
	Type      string    `json:"type"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// 请求结构体
type RegisterRequest struct {
	Username string   `json:"username" binding:"required"`
	Password string   `json:"password" binding:"required"`
	Email    string   `json:"email" binding:"required"`
	UserType UserType `json:"user_type" binding:"required"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreateTaskRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Content     string    `json:"content" binding:"required"`
	TaskType    string    `json:"task_type" binding:"required"`
	Points      int       `json:"points" binding:"required"`
	Deadline    time.Time `json:"deadline" binding:"required"`
}

type SubmitTaskRequest struct {
	TaskID  string `json:"task_id" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type ReviewTaskRequest struct {
	TaskID string `json:"task_id" binding:"required"`
	Pass   bool   `json:"pass"`
	Reason string `json:"reason"`
}

// 内存数据库
type Database struct {
	users         map[string]*User
	tasks         map[string]*Task
	pointsRecords map[string]*PointsRecord
	mu            sync.RWMutex
}

func NewDatabase() *Database {
	db := &Database{
		users:         make(map[string]*User),
		tasks:         make(map[string]*Task),
		pointsRecords: make(map[string]*PointsRecord),
	}

	// 创建默认管理员
	hashedPassword, _ := HashPassword("admin123")
	db.users["admin-001"] = &User{
		ID:        "admin-001",
		Username:  "admin",
		Password:  hashedPassword,
		Email:     "admin@example.com",
		UserType:  UserTypeAdmin,
		Points:    0,
		CreatedAt: time.Now(),
	}

	return db
}

// 用户相关方法
func (db *Database) CreateUser(user *User) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	for _, u := range db.users {
		if u.Username == user.Username {
			return fmt.Errorf("用户名已存在")
		}
	}

	db.users[user.ID] = user
	return nil
}

func (db *Database) GetUserByUsername(username string) (*User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	for _, user := range db.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, fmt.Errorf("用户不存在")
}

func (db *Database) GetUserByID(id string) (*User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	user, exists := db.users[id]
	if !exists {
		return nil, fmt.Errorf("用户不存在")
	}
	return user, nil
}

// 任务相关方法
func (db *Database) CreateTask(task *Task) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.tasks[task.ID] = task
	return nil
}

func (db *Database) GetTaskByID(id string) (*Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	task, exists := db.tasks[id]
	if !exists {
		return nil, fmt.Errorf("任务不存在")
	}
	return task, nil
}

func (db *Database) UpdateTask(task *Task) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[task.ID]; !exists {
		return fmt.Errorf("任务不存在")
	}

	db.tasks[task.ID] = task
	return nil
}

func (db *Database) DeleteTask(id string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[id]; !exists {
		return fmt.Errorf("任务不存在")
	}

	delete(db.tasks, id)
	return nil
}

func (db *Database) TakeTask(taskID, userID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[taskID]
	if !exists {
		return fmt.Errorf("任务不存在")
	}

	if task.Status != TaskStatusAvailable {
		return fmt.Errorf("任务不可领取")
	}

	now := time.Now()
	task.Status = TaskStatusTaken
	task.TakenBy = &userID
	task.TakenAt = &now

	return nil
}

func (db *Database) SubmitTask(taskID, userID, content string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[taskID]
	if !exists {
		return fmt.Errorf("任务不存在")
	}

	if task.TakenBy == nil || *task.TakenBy != userID {
		return fmt.Errorf("您未领取此任务")
	}

	if task.Status != TaskStatusTaken {
		return fmt.Errorf("任务状态不允许提交")
	}

	now := time.Now()
	task.Status = TaskStatusSubmitted
	task.SubmittedContent = &content
	task.SubmittedAt = &now

	return nil
}

func (db *Database) ReviewTask(taskID, reviewerID string, pass bool) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[taskID]
	if !exists {
		return fmt.Errorf("任务不存在")
	}

	if task.Status != TaskStatusSubmitted {
		return fmt.Errorf("任务状态不允许审核")
	}

	now := time.Now()
	task.ReviewedBy = &reviewerID
	task.ReviewedAt = &now

	if pass {
		task.Status = TaskStatusApproved

		// 给用户加分
		if task.TakenBy != nil {
			user, exists := db.users[*task.TakenBy]
			if exists {
				user.Points += task.Points

				// 添加积分记录
				recordID := generateID()
				db.pointsRecords[recordID] = &PointsRecord{
					ID:        recordID,
					UserID:    *task.TakenBy,
					TaskID:    task.ID,
					Points:    task.Points,
					Type:      "earn",
					Reason:    "完成任务: " + task.Title,
					CreatedAt: now,
				}
			}
		}
	} else {
		task.Status = TaskStatusRejected
	}

	return nil
}

// 查询方法
func (db *Database) SearchTasks(title, taskType, status string) ([]*Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var tasks []*Task
	for _, task := range db.tasks {
		match := true

		if title != "" && !strings.Contains(strings.ToLower(task.Title), strings.ToLower(title)) {
			match = false
		}

		if taskType != "" && task.TaskType != taskType {
			match = false
		}

		if status != "" && string(task.Status) != status {
			match = false
		}

		if match {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func (db *Database) GetUserPointsRecords(userID string) ([]*PointsRecord, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var records []*PointsRecord
	for _, record := range db.pointsRecords {
		if record.UserID == userID {
			records = append(records, record)
		}
	}
	return records, nil
}

func (db *Database) GetUserRanking() ([]*User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var users []*User
	for _, user := range db.users {
		users = append(users, user)
	}

	// 按积分排序
	sort.Slice(users, func(i, j int) bool {
		return users[i].Points > users[j].Points
	})

	return users, nil
}

// 辅助函数
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func generateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}

// 响应工具函数
func jsonResponse(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

func success(c *gin.Context, data interface{}) {
	jsonResponse(c, http.StatusOK, gin.H{
		"success": true,
		"message": "操作成功",
		"data":    data,
	})
}

func errorResponse(c *gin.Context, status int, message string) {
	jsonResponse(c, status, gin.H{
		"success": false,
		"message": message,
		"error":   message,
	})
}

// 中间件
func authMiddleware(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			errorResponse(c, http.StatusUnauthorized, "缺少认证令牌")
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			errorResponse(c, http.StatusUnauthorized, "无效的认证格式")
			c.Abort()
			return
		}

		username := parts[1]
		user, err := db.GetUserByUsername(username)
		if err != nil {
			errorResponse(c, http.StatusUnauthorized, "用户不存在")
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Set("userID", user.ID)
		c.Set("userType", user.UserType)
		c.Next()
	}
}

func adminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		userType, exists := c.Get("userType")
		if !exists || userType != UserTypeAdmin {
			errorResponse(c, http.StatusForbidden, "需要管理员权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

func main() {
	// 初始化数据库
	db := NewDatabase()

	r := gin.Default()

	// 公开路由
	r.POST("/api/register", func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			errorResponse(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		// 检查用户名是否已存在
		_, err := db.GetUserByUsername(req.Username)
		if err == nil {
			errorResponse(c, http.StatusBadRequest, "用户名已存在")
			return
		}

		hashedPassword, err := HashPassword(req.Password)
		if err != nil {
			errorResponse(c, http.StatusInternalServerError, "密码加密失败")
			return
		}

		user := &User{
			ID:        generateID(),
			Username:  req.Username,
			Password:  hashedPassword,
			Email:     req.Email,
			UserType:  req.UserType,
			Points:    0,
			CreatedAt: time.Now(),
		}

		if err := db.CreateUser(user); err != nil {
			errorResponse(c, http.StatusInternalServerError, "用户创建失败")
			return
		}

		success(c, gin.H{
			"id":        user.ID,
			"username":  user.Username,
			"user_type": user.UserType,
		})
	})

	r.POST("/api/login", func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			errorResponse(c, http.StatusBadRequest, "无效的请求参数")
			return
		}

		user, err := db.GetUserByUsername(req.Username)
		if err != nil {
			errorResponse(c, http.StatusUnauthorized, "用户名或密码错误")
			return
		}

		if !CheckPasswordHash(req.Password, user.Password) {
			errorResponse(c, http.StatusUnauthorized, "用户名或密码错误")
			return
		}

		success(c, gin.H{
			"id":        user.ID,
			"username":  user.Username,
			"user_type": user.UserType,
			"points":    user.Points,
			"token":     user.Username,
		})
	})

	// 需要认证的路由组
	auth := r.Group("/api")
	auth.Use(authMiddleware(db))
	{
		// 用户相关
		auth.GET("/profile", func(c *gin.Context) {
			userID, _ := c.Get("userID")
			user, err := db.GetUserByID(userID.(string))
			if err != nil {
				errorResponse(c, http.StatusNotFound, "用户不存在")
				return
			}
			user.Password = ""
			success(c, user)
		})

		auth.GET("/points/records", func(c *gin.Context) {
			userID, _ := c.Get("userID")
			records, err := db.GetUserPointsRecords(userID.(string))
			if err != nil {
				errorResponse(c, http.StatusInternalServerError, "获取积分记录失败")
				return
			}
			success(c, records)
		})

		auth.GET("/ranking", func(c *gin.Context) {
			users, err := db.GetUserRanking()
			if err != nil {
				errorResponse(c, http.StatusInternalServerError, "获取排名失败")
				return
			}
			success(c, users)
		})

		// 任务相关
		auth.GET("/tasks", func(c *gin.Context) {
			title := c.Query("title")
			taskType := c.Query("task_type")
			status := c.Query("status")

			tasks, err := db.SearchTasks(title, taskType, status)
			if err != nil {
				errorResponse(c, http.StatusInternalServerError, "查询任务失败")
				return
			}
			success(c, tasks)
		})

		auth.GET("/tasks/:id", func(c *gin.Context) {
			taskID := c.Param("id")
			task, err := db.GetTaskByID(taskID)
			if err != nil {
				errorResponse(c, http.StatusNotFound, "任务不存在")
				return
			}
			success(c, task)
		})

		auth.POST("/tasks/:id/take", func(c *gin.Context) {
			taskID := c.Param("id")
			userID, _ := c.Get("userID")

			if err := db.TakeTask(taskID, userID.(string)); err != nil {
				errorResponse(c, http.StatusBadRequest, err.Error())
				return
			}

			success(c, gin.H{
				"task_id":     taskID,
				"taken_by":    userID,
				"taken_at":    time.Now(),
				"task_status": "taken",
			})
		})

		auth.POST("/tasks/submit", func(c *gin.Context) {
			var req SubmitTaskRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				errorResponse(c, http.StatusBadRequest, "无效的请求参数")
				return
			}

			userID, _ := c.Get("userID")
			if err := db.SubmitTask(req.TaskID, userID.(string), req.Content); err != nil {
				errorResponse(c, http.StatusBadRequest, err.Error())
				return
			}

			success(c, gin.H{
				"task_id":      req.TaskID,
				"submitted_at": time.Now(),
				"task_status":  "submitted",
			})
		})

		// 管理员路由
		admin := auth.Group("/admin")
		admin.Use(adminOnly())
		{
			admin.POST("/tasks", func(c *gin.Context) {
				var req CreateTaskRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					errorResponse(c, http.StatusBadRequest, "无效的请求参数")
					return
				}

				userID, _ := c.Get("userID")
				task := &Task{
					ID:          generateID(),
					Title:       req.Title,
					Description: req.Description,
					Content:     req.Content,
					TaskType:    req.TaskType,
					Points:      req.Points,
					CreatedBy:   userID.(string),
					CreatedAt:   time.Now(),
					Deadline:    req.Deadline,
					Status:      TaskStatusAvailable,
				}

				if err := db.CreateTask(task); err != nil {
					errorResponse(c, http.StatusInternalServerError, "任务创建失败")
					return
				}

				success(c, gin.H{
					"task_id": task.ID,
				})
			})

			admin.PUT("/tasks/:id", func(c *gin.Context) {
				taskID := c.Param("id")
				var req map[string]interface{}
				if err := c.ShouldBindJSON(&req); err != nil {
					errorResponse(c, http.StatusBadRequest, "无效的请求参数")
					return
				}

				task, err := db.GetTaskByID(taskID)
				if err != nil {
					errorResponse(c, http.StatusNotFound, "任务不存在")
					return
				}

				// 更新字段
				if title, ok := req["title"].(string); ok {
					task.Title = title
				}
				if description, ok := req["description"].(string); ok {
					task.Description = description
				}
				if content, ok := req["content"].(string); ok {
					task.Content = content
				}
				if taskType, ok := req["task_type"].(string); ok {
					task.TaskType = taskType
				}
				if points, ok := req["points"].(float64); ok {
					task.Points = int(points)
				}

				if err := db.UpdateTask(task); err != nil {
					errorResponse(c, http.StatusInternalServerError, "任务更新失败")
					return
				}

				success(c, task)
			})

			admin.DELETE("/tasks/:id", func(c *gin.Context) {
				taskID := c.Param("id")
				if err := db.DeleteTask(taskID); err != nil {
					errorResponse(c, http.StatusBadRequest, err.Error())
					return
				}
				success(c, "任务删除成功")
			})

			admin.POST("/tasks/review", func(c *gin.Context) {
				var req ReviewTaskRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					errorResponse(c, http.StatusBadRequest, "无效的请求参数")
					return
				}

				reviewerID, _ := c.Get("userID")
				if err := db.ReviewTask(req.TaskID, reviewerID.(string), req.Pass); err != nil {
					errorResponse(c, http.StatusBadRequest, err.Error())
					return
				}

				success(c, gin.H{
					"task_id":     req.TaskID,
					"reviewed_by": reviewerID,
					"reviewed_at": time.Now(),
					"result":      req.Pass,
					"task_status": "approved",
				})
			})
		}
	}

	// 调试路由
	r.GET("/debug/users", func(c *gin.Context) {
		db.mu.RLock()
		defer db.mu.RUnlock()

		var users []*User
		for _, user := range db.users {
			userCopy := *user
			userCopy.Password = ""
			users = append(users, &userCopy)
		}
		c.JSON(200, gin.H{"users": users})
	})

	r.GET("/debug/tasks", func(c *gin.Context) {
		db.mu.RLock()
		defer db.mu.RUnlock()
		c.JSON(200, gin.H{"tasks": db.tasks})
	})

	log.Println("服务器启动在 :8080")
	log.Println("默认管理员账号: admin / admin123")
	r.Run(":8080")
}
