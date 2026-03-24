package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Models
type Question struct {
	ID          uint     `gorm:"primaryKey" json:"id"`
	Category    string   `json:"category"`
	Type        string   `json:"type"` // mcq, fill_blank, tf, debug
	Content     string   `json:"content"`
	Options     string   `json:"options"` // JSON string
	Answer      string   `json:"answer"`
	Explanation string   `json:"explanation"`
}

type UserResponse struct {
	ID         uint    `gorm:"primaryKey"`
	QuestionID uint    `json:"question_id"`
	Category   string  `json:"category"`
	IsCorrect  bool    `json:"is_correct"`
	TimeTaken  float64 `json:"time_taken"`
	CreatedAt  time.Time
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("quiz.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&Question{}, &UserResponse{})
	seedQuestions()

	r := gin.Default()
	r.Use(cors.Default())

	// API Routes
	r.GET("/api/questions", getQuestions)
	r.POST("/api/answer", submitAnswer)
	r.GET("/api/report", getReport)

	r.Run(":8080")
}

func getQuestions(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)

	var questions []Question
	db.Raw("SELECT * FROM questions ORDER BY RANDOM() LIMIT ?", limit).Scan(&questions)
	c.JSON(200, questions)
}

func submitAnswer(c *gin.Context) {
	var input struct {
		QuestionID uint    `json:"question_id"`
		UserAnswer string  `json:"user_answer"`
		TimeTaken  float64 `json:"time_taken"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var q Question
	db.First(&q, input.QuestionID)

	isCorrect := (q.Answer == input.UserAnswer)

	db.Create(&UserResponse{
		QuestionID: q.ID,
		Category:   q.Category,
		IsCorrect:  isCorrect,
		TimeTaken:  input.TimeTaken,
		CreatedAt:  time.Now(),
	})

	c.JSON(200, gin.H{
		"correct":     isCorrect,
		"answer":      q.Answer,
		"explanation": q.Explanation,
	})
}

func getReport(c *gin.Context) {
	type CategoryStat struct {
		Category string  `json:"category"`
		Accuracy float64 `json:"accuracy"`
		AvgTime  float64 `json:"avg_time"`
	}
	var stats []CategoryStat
	db.Raw(`SELECT category, 
			AVG(CASE WHEN is_correct THEN 100 ELSE 0 END) as accuracy, 
			AVG(time_taken) as avg_time 
			FROM user_responses GROUP BY category`).Scan(&stats)
	c.JSON(200, stats)
}

func seedQuestions() {
	var count int64
	db.Model(&Question{}).Count(&count)
	if count > 0 { return }

	questions := []Question{
		{Category: "Concurrency", Type: "mcq", Content: "What is the primary way to communicate between goroutines?", Options: `["Shared memory", "Channels", "Global variables", "Files"]`, Answer: "Channels", Explanation: "Go favors CSP (Communicating Sequential Processes) using channels."},
		{Category: "Datatypes", Type: "tf", Content: "A slice's zero value is nil.", Answer: "true", Explanation: "Uninitialized slices in Go are nil and have 0 length and capacity."},
		{Category: "Debug", Type: "debug", Content: "func main() { x := []int{1}; fmt.Println(x[1]) } - What error occurs?", Answer: "panic", Explanation: "This causes an 'index out of range' panic."},
		{Category: "File I/O", Type: "fill_blank", Content: "Which package is typically used to read files in Go?", Answer: "os", Explanation: "The 'os' package provides the Open and Read functions."},
		{Category: "Concurrency", Type: "mcq", Content: "Which keyword is used to start a goroutine?", Options: `["thread", "go", "async", "routine"]`, Answer: "go", Explanation: "The 'go' keyword prefixes a function call to run it concurrently."},
	}
	db.Create(&questions)
}