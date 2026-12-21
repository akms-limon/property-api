package main

import (
    "log"
    "os"

    "property-api/database"
    _ "property-api/routers"

    "github.com/beego/beego/v2/server/web"
    "github.com/joho/godotenv"
)

func main() {

    godotenv.Load()

    if err := database.Connect(); err != nil {
        log.Fatal(err)
    }

    defer database.Close()

    log.Println("PostgreSQL connected successfully")

    port := os.Getenv("PORT")

    if port == "" {
        port = "8080"
    }

    log.Println("Server running on port:", port)

    web.Run("0.0.0.0:" + port)
}