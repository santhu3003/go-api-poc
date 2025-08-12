package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}

var books = []Book{
	{ID: "1", Title: "1984", Author: "George Orwell", Quantity: 5},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", Quantity: 3},
	{ID: "3", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Quantity: 2},
}

func main() {
	router := gin.Default()
	router.GET("/books", getBooks)
	router.POST("/books", createBook)
	router.GET("/books/:id", getBookById)
	router.Run("localhost:8081")

}

func getBooks(c *gin.Context) {

	c.IndentedJSON(http.StatusOK, books)

}

func createBook(c *gin.Context) {
	var newBook Book
	if err := c.BindJSON(&newBook); err != nil {
		return
	}
	books = append(books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook)
}

func getBook(id string) (*Book, error) {
	for i, b := range books {
		if b.ID == id {
			return &books[i], nil
		}
	}
	return nil, fmt.Errorf("book not found")
}

func getBookById(c *gin.Context) {
	id := c.Param("id")
	book, err := getBook(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, book)
}
