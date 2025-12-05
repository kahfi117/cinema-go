package main

import (
	"formative-13/configs"
	"formative-13/routers"
)

func main() {
	configs.ConnectDB()
	defer func() {
		if configs.DB != nil {
			configs.DB.Close()
		}
	}()

	var PORT = ":8080"
	routers.StartServer().Run(PORT)

}
