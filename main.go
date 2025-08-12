package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin" // Gin framework for building REST APIs
)

// Book struct defines the data model for a book
type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}

// In-memory slice to store books
var books = []Book{
	{ID: "1", Title: "1984", Author: "George Orwell", Quantity: 5},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", Quantity: 3},
	{ID: "3", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Quantity: 2},
}

func main() {
	router := gin.Default() // Create a new Gin router with default middleware

	// Register GET endpoint to fetch all books
	router.GET("/books", getBooks)

	// Register POST endpoint to add a new book
	router.POST("/books", createBook)

	// Register GET endpoint to fetch a book by its ID
	router.GET("/books/:id", getBookById)

	router.Run("localhost:8081") // Start the server on localhost:8081
}

// Handler to return all books in JSON format
func getBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, books) // Send pretty-printed JSON response with HTTP 200
}

// Handler to create and add a new book
func createBook(c *gin.Context) {
	var newBook Book
	if err := c.BindJSON(&newBook); err != nil { // Bind incoming JSON to newBook struct
		return
	}
	books = append(books, newBook)              // Append new book to the slice
	c.IndentedJSON(http.StatusCreated, newBook) // Respond with HTTP 201 and created book
}

// Helper function to find a book by ID
func getBook(id string) (*Book, error) {
	for i, b := range books {
		if b.ID == id { // Check if ID matches
			return &books[i], nil // Return pointer to found book
		}
	}
	return nil, fmt.Errorf("book not found") // Return error if not found
}

// Handler to fetch a single book by its ID
func getBookById(c *gin.Context) {
	id := c.Param("id")      // Get ID from URL path
	book, err := getBook(id) // Call helper to find the book
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()}) // Send 404 if not found
		return
	}
	c.IndentedJSON(http.StatusOK, book) // Send found book with HTTP 200
}
