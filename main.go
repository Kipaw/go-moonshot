package main

import "moonshot/cmd"

// @title           Moonshot News API
// @version         1.0
// @description     API portal berita

// @host      localhost:8080
// @BasePath  /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Isi dengan: Bearer <token>

func main() {
	cmd.Execute()
}
