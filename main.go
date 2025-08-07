package main

import (
	"strconv"
	"github.com/gofiber/fiber/v2"
)

type Book struct{
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
}

var books []Book

func main() {
    app := fiber.New()

    books = append(books, Book{ID: 1, Title: "How to live", Author: "John Doe"})
    books = append(books, Book{ID: 2, Title: "Learning Go", Author: "Jane Smith"})

    app.Get("/books", getBooks)
    app.Get("/books/:id", getBook)
    app.Post("/books", createBook)
    app.Put("/books/:id", updateBook)

    app.Listen(":8080")
}

func getBooks(c *fiber.Ctx) error {
    return c.JSON(books)
}

func getBook(c *fiber.Ctx) error {
    bookId, err := strconv.Atoi(c.Params("id"))

    if err != nil {
        return c.Status(fiber.StatusBadRequest).SendString(err.Error())
    }

    for _, book := range books {
        if book.ID == bookId {
            return c.JSON(book)
        }
    }
    return c.Status(fiber.StatusNotFound).SendString("Not Found Kub")
}

func createBook(c *fiber.Ctx) error {
    book := new(Book)
    if error := c.BodyParser(book) ; error != nil {
        return c.Status(fiber.StatusBadRequest).SendString(error.Error())
    }
    books = append(books, *book)
    return c.JSON(book)
}

func updateBook(c *fiber.Ctx) error {
    bookId, err := strconv.Atoi(c.Params("id"))

    if err != nil {
        return c.Status(fiber.StatusBadRequest).SendString(err.Error())
    }

    bookUpdated := new(Book)
    if error := c.BodyParser(bookUpdated); error != nil {
        return c.Status(fiber.StatusBadRequest).SendString(error.Error())
    }

    for i, book := range books {
        if book.ID == bookId {
            books[i].Title = bookUpdated.Title
            books[i].Author = bookUpdated.Author
            return c.JSON(books[i])
        }
    }
}