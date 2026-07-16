package main

import (
    "log"
    "gollang-kuber/controllers"
    "gollang-kuber/models"
    "gollang-kuber/repositories"
    "github.com/labstack/echo/v4"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func main() {
    dsn := "host=127.0.0.1 user=sail password=password dbname=laravel port=5432 sslmode=disable"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Falha ao conectar no banco:", err)
    }

    // Executa a migração automática para criar/atualizar a tabela
    db.AutoMigrate(&models.ContaCorrente{})

    // Inicializa o repositório usando o banco de dados
    contaRepo := repositories.NovoPostgresContaRepository(db)
    
    // Inicializa o controller injetando o repositório
    contaCtrl := controllers.NovoContaController(contaRepo)

    e := echo.New()

    // Rotas de Gravar (POST) e Listar (GET)
    e.POST("/contas", contaCtrl.CriarConta)
    e.GET("/contas", contaCtrl.ListarContas)

    // Inicia o servidor na porta 8080
    e.Logger.Fatal(e.Start(":8080"))
}