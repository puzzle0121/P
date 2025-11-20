package database

import (
	"points-system/models"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type DB struct {
	users         map[string]*models.User
	tasks         map[string]*models.Task
	pointsRecords map[string]*models.PointsRecord
	mu            sync.RWMutex
}

func InitDB() *DB {
	db := &DB{
		users:         make(map[string]*models.User),
		tasks:         make(map[string]*models.Task),
		pointsRecords: make(map[string]*models.PointsRecord),
	}

	// 创建默认管理员
	hashedPassword, _ := HashPassword("admin123")
	db.users["admin-001"] = &models.User{
		ID:        GenerateID(),
		Username:  "admin",
		Password:  hashedPassword,
		Email:     "admin@example.com",
		UserType:  models.UserTypeAdmin,
		Points:    0,
		CreatedAt: time.Now(),
	}

	return db
}

// 用户相关操作
func (db *DB) CreateUser(user *models.User) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	for _, u := range db.users {
		if u.Username == user.Username {
			return &DatabaseError{Message: "用户名已存在"}
		}
	}

	db.users[user.ID] = user
	return nil
}

func (db *DB) GetUserByUsername(username string) (*models.User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	for _, user := range db.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, &DatabaseError{Message: "用户不存在"}
}

func (db *DB) GetUserByID(id string) (*models.User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	user, exists := db.users[id]
	if !exists {
		return nil, &DatabaseError{Message: "用户不存在"}
	}
	return user, nil
}

// 任务相关操作
func (db *DB) CreateTask(task *models.Task) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.tasks[task.ID] = task
	return nil
}

func (db *DB) GetTaskByID(id string) (*models.Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	task, exists := db.tasks[id]
	if !exists {
		return nil, &DatabaseError{Message: "任务不存在"}
	}
	return task, nil
}

func (db *DB) UpdateTask(task *models.Task) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[task.ID]; !exists {
		return &DatabaseError{Message: "任务不存在"}
	}

	db.tasks[task.ID] = task
	return nil
}

func (db *DB) DeleteTask(id string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[id]; !exists {
		return &DatabaseError{Message: "任务不存在"}
	}

	delete(db.tasks, id)
	return nil
}

func (db *DB) TakeTask(taskID, userID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[taskID]
	if !exists {
		return &DatabaseError{Message: "任务不存在"}
	}

	if task.Status != models.TaskStatusAvailable {
		return &DatabaseError{Message: "任务不可领取"}
	}

	now := time.Now()
	task.Status = models.TaskStatusTaken
	task.TakenBy = &userID
	task.TakenAt = &now

	return nil
}

func (db *DB) SubmitTask(taskID, userID, content string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[taskID]
	if !exists {
		return &DatabaseError{Message: "任务不存在"}
	}

	if task.TakenBy == nil || *task.TakenBy != userID {
		return &DatabaseError{Message: "您未领取此任务"}
	}

	if task.Status != models.TaskStatusTaken {
		return &DatabaseError{Message: "任务状态不允许提交"}
	}

	now := time.Now()
	task.Status = models.TaskStatusSubmitted
	task.SubmittedContent = &content
	task.SubmittedAt = &now

	return nil
}

func (db *DB) ReviewTask(taskID, reviewerID string, pass bool) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[taskID]
	if !exists {
		return &DatabaseError{Message: "任务不存在"}
	}

	if task.Status != models.TaskStatusSubmitted {
		return &DatabaseError{Message: "任务状态不允许审核"}
	}

	now := time.Now()
	task.ReviewedBy = &reviewerID
	task.ReviewedAt = &now

	if pass {
		task.Status = models.TaskStatusApproved

		// 给用户加分
		if task.TakenBy != nil {
			user, exists := db.users[*task.TakenBy]
			if exists {
				user.Points += task.Points

				// 添加积分记录
				recordID := GenerateID()
				db.pointsRecords[recordID] = &models.PointsRecord{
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
		task.Status = models.TaskStatusRejected
	}

	return nil
}

// 查询功能
func (db *DB) SearchTasks(criteria map[string]interface{}) ([]*models.Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var tasks []*models.Task
	for _, task := range db.tasks {
		match := true

		if title, ok := criteria["title"]; ok {
			if !strings.Contains(strings.ToLower(task.Title), strings.ToLower(title.(string))) {
				match = false
			}
		}

		if taskType, ok := criteria["task_type"]; ok {
			if task.TaskType != taskType.(string) {
				match = false
			}
		}

		if status, ok := criteria["status"]; ok {
			if string(task.Status) != status.(string) {
				match = false
			}
		}

		if match {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func (db *DB) GetUserPointsRecords(userID string) ([]*models.PointsRecord, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var records []*models.PointsRecord
	for _, record := range db.pointsRecords {
		if record.UserID == userID {
			records = append(records, record)
		}
	}
	return records, nil
}

func (db *DB) GetUserRanking() ([]*models.User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var users []*models.User
	for _, user := range db.users {
		users = append(users, user)
	}

	// 按积分排序
	sort.Slice(users, func(i, j int) bool {
		return users[i].Points > users[j].Points
	})

	return users, nil
}

// 调试功能
func (db *DB) GetAllUsers() ([]*models.User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var users []*models.User
	for _, user := range db.users {
		userCopy := *user
		userCopy.Password = ""
		users = append(users, &userCopy)
	}
	return users, nil
}

func (db *DB) GetAllTasks() ([]*models.Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var tasks []*models.Task
	for _, task := range db.tasks {
		tasks = append(tasks, task)
	}
	return tasks, nil
}

// 辅助函数 - 导出这些函数以便其他包使用
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}

// 数据库错误类型
type DatabaseError struct {
	Message string
}

func (e *DatabaseError) Error() string {
	return e.Message
}
