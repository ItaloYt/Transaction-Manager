package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/driver/sqlite"
)

var DB *gorm.DB
var Ctx context.Context

func main() {
	if db, err := gorm.Open(sqlite.Open("db.db"), &gorm.Config{}); err != nil {
		panic(fmt.Sprintf("FATAL: Failed to open database: %v\n", err))
	} else { DB = db }

	if err := DB.AutoMigrate(&Transaction{}); err != nil {
		panic(fmt.Sprintf("FATAL: Failed to auto migrate database: %v\n", err))
	}

	Ctx = context.Background()

	router := gin.Default()
	
	router.
	StaticFile("/", "index.html").
	StaticFile("/style.css", "style.css").
	StaticFile("/app.js", "app.js").
	StaticFile("/favicon.ico", "favicon.ico")

	RouteApi(router)

	server := http.Server{
		Addr: ":8080",
		Handler: router.Handler(),
	}

	_, _ = fmt.Printf("INFO: Starting server at http://localhost:8080")

	go func() {
		switch err := server.ListenAndServe(); err {
		case http.ErrServerClosed:
			return
		default:
			panic(fmt.Sprintf("FATAL: Failed to listen server: %v\n", err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	_ = <-stop

	if err := server.Shutdown(Ctx); err != nil {
		_, _ = fmt.Printf("ERROR: Failed to shutdown server: %v\n", err)
	}
}
