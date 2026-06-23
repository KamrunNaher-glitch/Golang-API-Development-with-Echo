package main

import (
	"golang-api-echo/Internal/config"
	"golang-api-echo/Internal/server"
)
func main(){
	cfg:=config.LoadEnv()
	db:=config.ConnectDatabase(cfg)
	server.Start(db, cfg)


}