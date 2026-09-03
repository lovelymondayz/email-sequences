package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "/app/data/sequences.db"
	}
	os.MkdirAll(filepath.Dir(dbPath), 0755)

	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		panic(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS sequences (
		id TEXT PRIMARY KEY, name TEXT, company_info TEXT, role_info TEXT, status TEXT DEFAULT 'draft', created_at TEXT
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS emails (
		id TEXT PRIMARY KEY, sequence_id TEXT, day INTEGER, subject TEXT, body TEXT, follow_up_days INTEGER, created_at TEXT
	)`)
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"service": "Email Sequences API", "version": "1.0.0"})
}

type SeqReq struct {
	Name    string `json:"name" binding:"required"`
	Company string `json:"company"`
	Role    string `json:"role"`
}

func createSequence(c *gin.Context) {
	var req SeqReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sid := uuid.New().String()
	company := req.Name
	role := req.Role
	if role == "" {
		role = "decision maker"
	}

	_, err := db.Exec("INSERT INTO sequences (id,name,company_info,role_info,status,created_at) VALUES (?,?,?,?,?,?)",
		sid, req.Name, company, role, "generated", time.Now().Format(time.RFC3339))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type Email struct {
		Day     int
		Subject string
		Body    string
	}

	emails := []Email{
		{0, fmt.Sprintf("Quick question about %s", company), fmt.Sprintf("Hi there,\n\nI noticed %s is doing impressive work in the space. I'd love to learn more about your priorities.\n\nWould you be open to a quick 15-minute call this week?\n\nBest regards", company)},
		{1, fmt.Sprintf("Following up — %s", company), fmt.Sprintf("Hi again,\n\nJust wanted to follow up on my previous email. I understand you're busy.\n\nI have a few ideas that could help %s save time and increase results. Worth a brief conversation?\n\nBest", company)},
		{3, fmt.Sprintf("Quick value add for %s", company), fmt.Sprintf("Hi,\n\nCame across this insight that might be relevant for %s:\n\nMost %s teams we work with struggle with efficiency in their outreach. We've helped similar companies increase results by 30%%+.\n\nWorth a quick chat to see if this applies to you?\n\nBest", company, role)},
		{7, "Should I close your file?", fmt.Sprintf("Hi,\n\nI haven't heard back, so I assume timing isn't right. Should I close your file and reach out again in a few months?\n\nNo pressure either way — just want to respect your time.\n\nBest")},
		{14, fmt.Sprintf("Reconnecting — %s", company), fmt.Sprintf("Hi,\n\nIt's been a couple weeks since we connected. Wanted to circle back because we just launched something that could be relevant for %s.\n\nOpen to a quick conversation?\n\nBest", company)},
	}

	for _, email := range emails {
		eid := uuid.New().String()
		_, err := db.Exec("INSERT INTO emails (id,sequence_id,day,subject,body,follow_up_days,created_at) VALUES (?,?,?,?,?,?,?)",
			eid, sid, email.Day, email.Subject, email.Body, email.Day, time.Now().Format(time.RFC3339))
		if err != nil {
			continue
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"sequence_id": sid,
		"name":        req.Name,
		"message":     "Sequence generated successfully",
	})
}

func listSequences(c *gin.Context) {
	rows, err := db.Query("SELECT * FROM sequences ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var seqs []gin.H
	for rows.Next() {
		var id, name, companyInfo, roleInfo, status, createdAt string
		rows.Scan(&id, &name, &companyInfo, &roleInfo, &status, &createdAt)
		seqs = append(seqs, gin.H{
			"id": id, "name": name, "company_info": companyInfo, "role_info": roleInfo,
			"status": status, "created_at": createdAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"sequences": seqs})
}

func getSequence(c *gin.Context) {
	sid := c.Param("sid")
	var id, name, companyInfo, roleInfo, status, createdAt string
	err := db.QueryRow("SELECT * FROM sequences WHERE id=?", sid).Scan(&id, &name, &companyInfo, &roleInfo, &status, &createdAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sequence not found"})
		return
	}

	rows, err := db.Query("SELECT * FROM emails WHERE sequence_id=? ORDER BY day", sid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var emails []gin.H
	for rows.Next() {
		var id, sequenceID, subject, body string
		var day, followUpDays int
		var createdAt string
		rows.Scan(&id, &sequenceID, &day, &subject, &body, &followUpDays, &createdAt)
		emails = append(emails, gin.H{
			"id": id, "sequence_id": sequenceID, "day": day, "subject": subject,
			"body": body, "follow_up_days": followUpDays, "created_at": createdAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"id": id, "name": name, "company_info": companyInfo, "role_info": roleInfo,
		"status": status, "created_at": createdAt, "emails": emails,
	})
}

func main() {
	initDB()
	defer db.Close()

	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "*")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Next()
	})

	r.GET("/health", health)
	r.GET("/", root)
	r.POST("/sequences", createSequence)
	r.GET("/sequences", listSequences)
	r.GET("/sequences/:sid", getSequence)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	r.Run(":" + port)
}
