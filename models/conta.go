package models

import "time"

// Modelo base Conta (parecido com uma classe abstrata/base no Node)
type Conta struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Titular   string    `gorm:"type:varchar(100);not null" json:"titular"`
	Saldo     float64   `gorm:"type:numeric(15,2);default:0" json:"saldo"`
	CreatedAt time.Time `json:"created_at"`
}

// Modelo ContaCorrente que estende Conta via composição
type ContaCorrente struct {
	Conta               // Composição: herda todos os campos de Conta automaticamente
	Limite float64      `gorm:"type:numeric(15,2);default:0" json:"limite"`
	Tarifa float64      `gorm:"type:numeric(15,2);default:0" json:"tarifa"`
}