package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	"github.com/gin-gonic/gin"
)

type Command struct {
	ID        int64           `json:"id"`
	Action    string          `json:"action"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
	SourceIP  string          `json:"source_ip"`
}

var db *sql.DB

func initDB() {
	connStr := "host=localhost port=5432 user=user password=password dbname=appdb sslmode=disable"
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS commands (
		id SERIAL PRIMARY KEY,
		action VARCHAR(255) NOT NULL,
		payload JSONB NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		source_ip VARCHAR(50)
	);`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Database connected and table ready")
}

func main() {
	initDB()
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.GET("/api/commands", func(c *gin.Context) {
		rows, err := db.Query("SELECT id, action, payload, created_at, source_ip FROM commands ORDER BY created_at DESC")
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var commands []Command
		for rows.Next() {
			var cmd Command
			var payloadBytes []byte
			err := rows.Scan(&cmd.ID, &cmd.Action, &payloadBytes, &cmd.CreatedAt, &cmd.SourceIP)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			cmd.Payload = payloadBytes
			commands = append(commands, cmd)
		}
		c.JSON(200, commands)
	})

	r.POST("/api/commands", func(c *gin.Context) {
		var cmd Command
		if err := c.ShouldBindJSON(&cmd); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		ip := c.ClientIP()

		_, err := db.Exec(
			"INSERT INTO commands (action, payload, source_ip) VALUES ($1, $2, $3)",
			cmd.Action, cmd.Payload, ip,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		log.Printf("New command received: %s from %s", cmd.Action, ip)
		c.JSON(201, gin.H{"status": "ok", "message": "Command saved"})
	})

	fmt.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
