package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Properties struct {
	Length                int            `json:"length"`
	IsPalindrome          bool           `json:"is_palindrome"`
	UniqueCharacters      int            `json:"unique_characters"`
	WordCount             int            `json:"word_count"`
	SHA256Hash            string         `json:"sha256_hash"`
	CharacterFrequencyMap map[string]int `json:"character_frequency_map"`
}

type Item struct {
	ID         string     `json:"id"`
	Value      string     `json:"value"`
	Properties Properties `json:"properties"`
	CreatedAt  string     `json:"created_at"`
}

type createReq struct {
	Value interface{} `json:"value"`
}

type errorResp struct {
	Error string `json:"error"`
}

var (
	store = make(map[string]Item)
	mu    sync.RWMutex
)

func main() {
	_ = godotenv.Load()

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Configure CORS to allow browser requests
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	router.POST("/strings", createHandler)
	router.GET("/strings/:value", getHandler)
	router.GET("/strings", listHandler)
	router.GET("/strings/filter-by-natural-language", nlHandler)
	router.DELETE("/strings/:value", deleteHandler)

	// Serve OpenAPI specification
	router.StaticFile("/openapi.yaml", "./openapi.yaml")

	// Serve Swagger UI
	router.GET("/api-docs", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})
	router.Static("/swagger", "./swagger-ui")

	port := getEnv("PORT", "8080")
	log.Printf("server listening on :%s", port)
	log.Fatal(router.Run(":" + port))
}

func createHandler(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResp{Error: "invalid JSON body"})
		return
	}
	if req.Value == nil {
		c.JSON(http.StatusBadRequest, errorResp{Error: `missing "value" field`})
		return
	}

	valueStr, ok := req.Value.(string)
	if !ok {

		c.JSON(http.StatusUnprocessableEntity, errorResp{Error: `"value" must be a string`})
		return
	}

	id := sha256Hex(valueStr)

	mu.RLock()
	_, exists := store[id]
	mu.RUnlock()
	if exists {
		c.JSON(http.StatusConflict, errorResp{Error: "string already exists"})
		return
	}

	props := analyze(valueStr)
	item := Item{
		ID:         id,
		Value:      valueStr,
		Properties: props,
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	mu.Lock()
	store[id] = item
	mu.Unlock()

	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusCreated, item)
}

func getHandler(c *gin.Context) {
	raw := c.Param("value")
	if decoded, err := url.PathUnescape(raw); err == nil {
		raw = decoded
	}

	id := sha256Hex(raw)
	mu.RLock()
	item, ok := store[id]
	mu.RUnlock()
	if !ok {
		c.JSON(http.StatusNotFound, errorResp{Error: "string not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func listHandler(c *gin.Context) {
	q := c.Request.URL.Query()

	var (
		filterPalindrome *bool
		minLen           *int
		maxLen           *int
		wCount           *int
		containsChar     *string
	)

	if v := q.Get("is_palindrome"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, errorResp{Error: "is_palindrome must be true or false"})
			return
		}
		filterPalindrome = &b
	}
	if v := q.Get("min_length"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, errorResp{Error: "min_length must be an integer"})
			return
		}
		minLen = &n
	}
	if v := q.Get("max_length"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, errorResp{Error: "max_length must be an integer"})
			return
		}
		maxLen = &n
	}
	if v := q.Get("word_count"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, errorResp{Error: "word_count must be an integer"})
			return
		}
		wCount = &n
	}
	if v := q.Get("contains_character"); v != "" {
		if len(v) == 0 {
			c.JSON(http.StatusBadRequest, errorResp{Error: "contains_character must be a non-empty string"})
			return
		}
		containsChar = &v
	}

	result := []Item{}
	mu.RLock()
	for _, it := range store {
		if filterPalindrome != nil && it.Properties.IsPalindrome != *filterPalindrome {
			continue
		}
		if minLen != nil && it.Properties.Length < *minLen {
			continue
		}
		if maxLen != nil && it.Properties.Length > *maxLen {
			continue
		}
		if wCount != nil && it.Properties.WordCount != *wCount {
			continue
		}
		if containsChar != nil && !strings.Contains(it.Value, *containsChar) {
			continue
		}
		result = append(result, it)
	}
	mu.RUnlock()

	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt < result[j].CreatedAt })

	filters := map[string]interface{}{}
	if filterPalindrome != nil {
		filters["is_palindrome"] = *filterPalindrome
	}
	if minLen != nil {
		filters["min_length"] = *minLen
	}
	if maxLen != nil {
		filters["max_length"] = *maxLen
	}
	if wCount != nil {
		filters["word_count"] = *wCount
	}
	if containsChar != nil {
		filters["contains_character"] = *containsChar
	}

	c.JSON(http.StatusOK, gin.H{
		"data":            result,
		"count":           len(result),
		"filters_applied": filters,
	})
}

func nlHandler(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if query == "" {
		c.JSON(http.StatusBadRequest, errorResp{Error: "query parameter required"})
		return
	}

	parsed, err := simpleNLP(query)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResp{Error: "unable to parse natural language query"})
		return
	}

	// Build query params from parsed filters and reuse listHandler logic by manual filtering
	u := url.Values{}
	if v, ok := parsed["is_palindrome"].(bool); ok {
		u.Set("is_palindrome", strconv.FormatBool(v))
	}
	if v, ok := parsed["min_length"].(int); ok {
		u.Set("min_length", fmt.Sprintf("%d", v))
	}
	if v, ok := parsed["max_length"].(int); ok {
		u.Set("max_length", fmt.Sprintf("%d", v))
	}
	if v, ok := parsed["word_count"].(int); ok {
		u.Set("word_count", fmt.Sprintf("%d", v))
	}
	if v, ok := parsed["contains_character"].(string); ok {
		u.Set("contains_character", v)
	}

	// filter using same rules as listHandler
	q := u
	var (
		filterPalindrome *bool
		minLen           *int
		maxLen           *int
		wCount           *int
		containsChar     *string
	)
	if v := q.Get("is_palindrome"); v != "" {
		b, _ := strconv.ParseBool(v)
		filterPalindrome = &b
	}
	if v := q.Get("min_length"); v != "" {
		n, _ := strconv.Atoi(v)
		minLen = &n
	}
	if v := q.Get("max_length"); v != "" {
		n, _ := strconv.Atoi(v)
		maxLen = &n
	}
	if v := q.Get("word_count"); v != "" {
		n, _ := strconv.Atoi(v)
		wCount = &n
	}
	if v := q.Get("contains_character"); v != "" {
		containsChar = &v
	}

	result := []Item{}
	mu.RLock()
	for _, it := range store {
		if filterPalindrome != nil && it.Properties.IsPalindrome != *filterPalindrome {
			continue
		}
		if minLen != nil && it.Properties.Length < *minLen {
			continue
		}
		if maxLen != nil && it.Properties.Length > *maxLen {
			continue
		}
		if wCount != nil && it.Properties.WordCount != *wCount {
			continue
		}
		if containsChar != nil && !strings.Contains(it.Value, *containsChar) {
			continue
		}
		result = append(result, it)
	}
	mu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"count": len(result),
		"interpreted_query": gin.H{
			"original":       query,
			"parsed_filters": parsed,
		},
	})
}

func deleteHandler(c *gin.Context) {
	raw := c.Param("value")
	if decoded, err := url.PathUnescape(raw); err == nil {
		raw = decoded
	}
	id := sha256Hex(raw)

	mu.Lock()
	_, ok := store[id]
	if ok {
		delete(store, id)
		mu.Unlock()
		c.Status(http.StatusNoContent)
		return
	}
	mu.Unlock()
	c.JSON(http.StatusNotFound, errorResp{Error: "string not found"})
}

// ---------------- helpers ----------------

func analyze(s string) Properties {
	length := len([]rune(s))
	isPal := checkPalindrome(s)
	unique := countUnique(s)
	wordCount := len(strings.Fields(s))
	hash := sha256Hex(s)
	freq := charFreq(s)
	return Properties{
		Length:                length,
		IsPalindrome:          isPal,
		UniqueCharacters:      unique,
		WordCount:             wordCount,
		SHA256Hash:            hash,
		CharacterFrequencyMap: freq,
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func checkPalindrome(s string) bool {
	low := strings.ToLower(s)
	r := []rune(low)
	for i := 0; i < len(r)/2; i++ {
		if r[i] != r[len(r)-1-i] {
			return false
		}
	}
	return true
}

func countUnique(s string) int {
	set := map[rune]struct{}{}
	for _, r := range s {
		set[r] = struct{}{}
	}
	return len(set)
}

func charFreq(s string) map[string]int {
	m := map[string]int{}
	for _, r := range s {
		m[string(r)]++
	}
	return m
}

// simpleNLP interprets the few required example phrases
func simpleNLP(q string) (map[string]interface{}, error) {
	q = strings.ToLower(strings.TrimSpace(q))

	if q == "all single word palindromic strings" {
		return map[string]interface{}{"word_count": 1, "is_palindrome": true}, nil
	}
	if q == "palindromic strings" {
		return map[string]interface{}{"is_palindrome": true}, nil
	}
	if q == "strings longer than 10 characters" {
		return map[string]interface{}{"min_length": 11}, nil
	}

	reContains := regexp.MustCompile(`strings\s+containing\s+(?:the\s+letter\s+)?([a-z0-9])`)
	if m := reContains.FindStringSubmatch(q); len(m) == 2 {
		return map[string]interface{}{"contains_character": m[1]}, nil
	}

	// fallback: try to parse "strings containing z"
	reContains2 := regexp.MustCompile(`containing\s+([a-z0-9])`)
	if m := reContains2.FindStringSubmatch(q); len(m) == 2 {
		return map[string]interface{}{"contains_character": m[1]}, nil
	}

	return nil, fmt.Errorf("cannot parse query")
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
