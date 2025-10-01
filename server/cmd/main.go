package main

import (
	"log"

	"github.com/PatrochR/chat_app/db"
	"github.com/PatrochR/chat_app/internal/user"
	"github.com/PatrochR/chat_app/internal/ws"
	"github.com/PatrochR/chat_app/router"
)

func main() {
	db, err := db.NewDatabase()
	if err != nil {
		log.Fatal(err)
	}
	userRepo := user.NewRepository(db.GetDB())
	userSrv := user.NewService(userRepo)
	userHandler := user.NewHandler(userSrv)

	hub := ws.NewHub()
	wsHandler := ws.NewHandler(hub)
	hub.Run()

	router.InitRouter(userHandler, wsHandler)
	router.Start(":8080")
}
