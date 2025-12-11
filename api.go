package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Response struct {
	Expenses []Transaction `json:"expenses"`
	Categories []Category `json:"categories"`
}

func RouteApi(router *gin.Engine) {
	router.
	Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods: []string{ "GET", "POST", "PUT", "DELETE" },
		AllowHeaders: []string{ "Content-Type" },
	})).
	GET("/api/transactions", func(c *gin.Context) {
		id := c.Query("id")
		
		if id == "" {
			expenses, err := gorm.G[Transaction](DB).Find(Ctx)
			if err != nil {
				_ = c.Error(err)
				return
			}

			c.AsciiJSON(http.StatusOK, Response{
				Expenses: expenses,
			})
		} else {
			expense, err := gorm.G[Transaction](DB).Where("id = ?", id).First(Ctx)
			if err != nil {
				_ = c.Error(err)
				return
			}

			c.AsciiJSON(http.StatusOK, expense)
		}
	}).
	POST("/api/transactions", func(c *gin.Context) {
		var transaction Transaction
		c.BindJSON(&transaction)

		transaction.Id = GenerateId()
		for _, err := gorm.G[Transaction](DB).Where("id = ?", transaction.Id).First(Ctx); err != gorm.ErrRecordNotFound; transaction.Id = GenerateId() {
			if err == nil { continue }

			_ = c.Error(err)
			return
		}

		if err := gorm.G[Transaction](DB).Create(Ctx, &transaction); err != nil {
			_ = c.Error(err)
			return
		}

		c.AsciiJSON(http.StatusOK, transaction)
	}).
	DELETE("/api/transactions", func(c *gin.Context) {
		id := c.Query("id")
		if id == "" {
			_ = c.Error(fmt.Errorf("ERROR: Expected transaction ID at DELETE /api/transactions"))
			return
		}

		if _, err := gorm.G[Transaction](DB).Where("id = ?", id).Delete(Ctx); err != nil {
			_ = c.Error(err)
			return
		}

		c.Status(http.StatusOK)
	}).
	GET("/api/categories", func(c *gin.Context) {
		c.AsciiJSON(http.StatusOK, Response{
			Categories: []Category{},
		})
	}).
	GET("/api/summary", func(c *gin.Context) {
		var summary = Summary {
			ByCategory: make(map[string]float64),
		}

		transactions, err := gorm.G[Transaction](DB).Find(Ctx)
		if err != nil {
			_ = c.Error(err)
			return
		}

		for _, transaction := range transactions {
			switch transaction.Type {
			case "income":
				summary.TotalIncome += transaction.Amount
				summary.Balance += transaction.Amount

			case "expense":
				summary.TotalExpenses += transaction.Amount
				summary.Balance -= transaction.Amount
				summary.ByCategory[transaction.Category] += transaction.Amount

			default:
				_ = c.Error(fmt.Errorf("Invalid transaction type '%s'", transaction.Type))
				return
			}
		}

		c.AsciiJSON(http.StatusOK, summary)
	})
}

func GenerateId() string {
	return string(strconv.AppendUint([]byte{}, rand.Uint64(), 10))
}
