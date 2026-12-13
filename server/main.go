package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
)

type Book struct {
	Title string `json:"title"`
	Authors []string `json:"author"`
	Year int `json:"publish_year"`
	CoverID int `json:"cover_id"`
}

type SearchResponse struct {
	Amount int `json:"numFound"`
	Docs []Book `json:"docs"`
}

const (
	API = "https://openlibrary.org/search.json?q="
)

func SeachBooks(name string) (SearchResponse, error) {
	name = url.QueryEscape(name)
	endpoint := API + name + "&limit=10"

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Get(endpoint)
	if err != nil {
		log.Println("ERROR: " + err.Error())
		return SearchResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("ERROR: " + resp.Status)
		return SearchResponse{}, err
	}

	var result SearchResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return SearchResponse{}, err
	}

	return result, nil
}


func main()  {
	r := gin.Default()
	r.LoadHTMLGlob("../client/*")


	r.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong!",
		})
	})

	test, err := SeachBooks("Leo Tolstoy")
	if err != nil {
		log.Println("ERROR: " + err.Error())
	}

	for _, b := range test.Docs {
		fmt.Println(b.Title)
	}

	r.GET("/", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "index.html", gin.H{
			"Title": test.Docs[0].Title,
			"Author": "Leo Tolstoy",
			"Amount": test.Amount,
		})
	})
	
	r.Run(":5173")
}
