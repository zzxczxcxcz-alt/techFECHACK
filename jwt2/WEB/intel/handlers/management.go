package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"proj/intel/models"
	"proj/intel/services"
	"proj/utils"
	"time"

	"gorm.io/gorm"
)

func addStatosta(w http.ResponseWriter, r *http.Request) {
	_, err := utils.GetUserFromCookie(r) // получаем claims
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	if r.Method == http.MethodPost {
		studentEmail := r.FormValue("student_email")
		headmanGroup := r.FormValue("headman_group")

		fmt.Printf("Получены данные: email=%s, group=%s\n", studentEmail, headmanGroup)

		db := services.GetDB()

		// Находим студента по email (УБЕРИ проверку роли)
		var student models.User
		result := db.Where("email = ?", studentEmail).First(&student)

		if result.Error != nil {
			fmt.Printf("Ошибка поиска студента: %v\n", result.Error)
			http.Error(w, "Студент не найден", http.StatusBadRequest)
			return
		}

		fmt.Printf("Найден студент: %s, текущая роль: %s\n", student.Name, student.Role)

		// Меняем роль на headman и назначаем группу
		student.Role = "headman"
		student.HeadmanGroup = headmanGroup

		result = db.Save(&student)
		if result.Error != nil {
			fmt.Printf("Ошибка сохранения: %v\n", result.Error)
			http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
			return
		}

		fmt.Printf("Роль успешно изменена на: %s\n", student.Role)
		http.Redirect(w, r, "/dashboard/", http.StatusFound)
		return
	}
	templates.ExecuteTemplate(w, "starostaCreate.html", nil)
}

func GetUsersByGroup(db *gorm.DB, group string) ([]models.User, error) {
	var users []models.User
	if err := db.Where("`group` = ? AND deleted_at IS NULL", group).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// Обработчик отметки присутствия/отсутствия
func MarkAttendance(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		UserID uint   `json:"user_id"`
		Status string `json:"status"` // "present" или "absent"
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	db := services.GetDB()
	today := time.Now().Format("2006-01-02")

	// Ищем существующую запись за сегодня
	var attendance models.Attendance
	result := db.Where("user_id = ? AND DATE(date) = ?", request.UserID, today).First(&attendance)

	if result.Error == nil {
		// Обновляем существующую запись
		if request.Status == "present" {
			attendance.HoursMissed = 0
			attendance.Reason = "Присутствовал"
		} else {
			attendance.HoursMissed = 4 // стандартное значение для отсутствия
			attendance.Reason = "Отсутствовал"
		}

		if err := db.Save(&attendance).Error; err != nil {
			http.Error(w, "Ошибка обновления записи", http.StatusInternalServerError)
			return
		}
	} else {
		// Создаём новую запись, если не найдена
		hoursMissed := 0
		reason := "Присутствовал"

		if request.Status == "absent" {
			hoursMissed = 4
			reason = "Отсутствовал"
		}

		attendance = models.Attendance{
			UserID:      request.UserID,
			Date:        time.Now(),
			HoursMissed: hoursMissed,
			Reason:      reason,
		}

		if err := db.Create(&attendance).Error; err != nil {
			http.Error(w, "Ошибка создания записи", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Статус обновлен",
	})
}

// Функция для получения текущих статусов (опционально)
func GetTodayAttendance(w http.ResponseWriter, r *http.Request) {
	db := services.GetDB()
	today := time.Now().Format("2006-01-02")

	var attendances []models.Attendance
	if err := db.Where("DATE(date) = ?", today).Find(&attendances).Error; err != nil {
		http.Error(w, "Ошибка получения данных", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(attendances)
}

// Добавьте во второй файл handlers
func GetStudentStats(w http.ResponseWriter, r *http.Request) {
	claims, err := utils.GetUserFromCookie(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	db := services.GetDB()
	var student models.User
	if err := db.Where("email = ?", claims.Email).First(&student).Error; err != nil {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	// Статистика за текущую неделю
	var weeklyStats struct {
		TotalHours int
		AbsentDays int
	}

	weekStart := time.Now().AddDate(0, 0, -int(time.Now().Weekday())+1) // Начало недели (понедельник)
	db.Model(&models.Attendance{}).
		Select("SUM(hours_missed) as total_hours, COUNT(*) as absent_days").
		Where("user_id = ? AND date >= ?", student.ID, weekStart).
		Scan(&weeklyStats)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"student_name": student.Name,
		"group":        student.Group,
		"weekly_stats": weeklyStats,
	})
}

func chats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	// Получаем текущего пользователя
	_, err := utils.GetUserFromCookie(r)
	if err != nil {
		http.Error(w, "Неавторизован", http.StatusUnauthorized)
		return
	}
	userID, err := utils.GetUserIDFromCookie(r)

	// Получаем список всех пользователей (исключая текущего)
	var users []models.User
	result := services.GetDB().Where("id != ?", userID).Find(&users)
	if result.Error != nil {
		http.Error(w, "Ошибка загрузки пользователей", http.StatusInternalServerError)
		return
	}

	// Создаем данные для шаблона
	data := map[string]interface{}{
		"Users": users,
	}

	templates.ExecuteTemplate(w, "chats.html", data)
}

func GetAllCuratorGroups() ([]models.Groupfromcur, error) {
	db := services.GetDB()
	var curatorGroups []models.Groupfromcur

	// Достаём все записи из таблицы groupfromcurs
	if err := db.Find(&curatorGroups).Error; err != nil {
		return nil, err
	}

	return curatorGroups, nil
}
