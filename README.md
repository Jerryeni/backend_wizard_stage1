# String Analyzer API (Go + Gin)

A RESTful API that analyzes strings, stores computed properties, supports filtering (including basic natural-language queries), and deletion.

## Testing the API Endpoints

### Base URLs
**Local Development:** `http://localhost:8080`
**Production:** `https://backendwizardstage1-production.up.railway.app`

### API Documentation Access
**Local:** `http://localhost:8080/api-docs`
**Production:** `https://backendwizardstage1-production.up.railway.app/api-docs`

### 1. Test Creating Strings
```bash
# Local development (default)
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "hello world"}'

# Production API
curl -X POST https://backendwizardstage1-production.up.railway.app/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "hello world"}'

# Create a palindrome (local)
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "radar"}'
```

**Expected Response:**
```json
{
  "id": "5d41402abc4b2a76b9719d911017c592",
  "value": "hello world",
  "properties": {
    "length": 11,
    "is_palindrome": false,
    "unique_characters": 10,
    "word_count": 2,
    "sha256_hash": "5d41402abc4b2a76b9719d911017c592",
    "character_frequency_map": {
      "h": 1,
      "e": 1,
      "l": 3,
      "o": 2,
      "w": 1,
      "r": 1,
      "d": 1
    }
  },
  "created_at": "2025-10-22T04:47:29Z"
}
```

### 2. Test Retrieving Strings
```bash
# Get a specific string (URL encode the value)
curl "http://localhost:8080/strings/hello%20world"

# Test with a string that doesn't exist
curl "http://localhost:8080/strings/nonexistent"
```

### 3. Test Listing and Filtering
```bash
# List all strings
curl http://localhost:8080/strings

# Filter by palindrome status
curl "http://localhost:8080/strings?is_palindrome=true"
curl "http://localhost:8080/strings?is_palindrome=false"

# Filter by length
curl "http://localhost:8080/strings?min_length=5"
curl "http://localhost:8080/strings?max_length=20"
curl "http://localhost:8080/strings?min_length=5&max_length=15"

# Filter by word count
curl "http://localhost:8080/strings?word_count=1"
curl "http://localhost:8080/strings?word_count=2"

# Filter by character
curl "http://localhost:8080/strings?contains_character=a"

# Combine multiple filters
curl "http://localhost:8080/strings?is_palindrome=false&min_length=10&contains_character=e"
```

### 4. Test Natural Language Queries
```bash
# Find palindromic strings
curl "http://localhost:8080/strings/filter-by-natural-language?query=palindromic%20strings"

# Find single word palindromes
curl "http://localhost:8080/strings/filter-by-natural-language?query=all%20single%20word%20palindromic%20strings"

# Find strings longer than 10 characters
curl "http://localhost:8080/strings/filter-by-natural-language?query=strings%20longer%20than%2010%20characters"

# Find strings containing specific characters
curl "http://localhost:8080/strings/filter-by-natural-language?query=strings%20containing%20a"
curl "http://localhost:8080/strings/filter-by-natural-language?query=containing%20x"
```

### 5. Test Deleting Strings
```bash
# Delete a string
curl -X DELETE "http://localhost:8080/strings/hello%20world"

# Try to delete the same string again (should return 404)
curl -X DELETE "http://localhost:8080/strings/hello%20world"

# Verify deletion by trying to retrieve it
curl "http://localhost:8080/strings/hello%20world"
```

### 6. Complete Testing Workflow
```bash
# 1. Clear any existing data and start fresh
# (Note: No clear endpoint exists, restart the server if needed)

# 2. Create test data
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "radar"}'           # palindrome, 1 word

curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "hello"}'            # not palindrome, 1 word

curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "level"}'            # palindrome, 1 word

curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "hello world"}'      # not palindrome, 2 words

# 3. Test retrieval
curl "http://localhost:8080/strings/radar"
curl "http://localhost:8080/strings/hello%20world"

# 4. Test filtering
curl "http://localhost:8080/strings?is_palindrome=true"
curl "http://localhost:8080/strings?word_count=1"
curl "http://localhost:8080/strings?min_length=5"

# 5. Test natural language
curl "http://localhost:8080/strings/filter-by-natural-language?query=palindromic%20strings"
curl "http://localhost:8080/strings/filter-by-natural-language?query=all%20single%20word%20palindromic%20strings"

# 6. Test deletion
curl -X DELETE "http://localhost:8080/strings/hello"
curl "http://localhost:8080/strings?word_count=1"  # Should not include "hello"
```

### 7. Error Testing
```bash
# Test invalid JSON
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"invalid": "json"}'

# Test missing value field
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"other": "field"}'

# Test non-string value
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value": 123}'

# Test invalid filter parameters
curl "http://localhost:8080/strings?is_palindrome=maybe"
curl "http://localhost:8080/strings?min_length=notanumber"

# Test natural language with unsupported query
curl "http://localhost:8080/strings/filter-by-natural-language?query=unsupported%20query"

# Production API examples
curl -X POST https://backendwizardstage1-production.up.railway.app/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "radar"}'

curl "https://backendwizardstage1-production.up.railway.app/strings?is_palindrome=true"
```

## **Testing the Production API**

You can test the live production API at `https://backendwizardstage1-production.up.railway.app` using any of these methods:

### **Interactive Testing (Recommended)**
- **Swagger UI:** Visit `https://backendwizardstage1-production.up.railway.app/api-docs`
- **All endpoints ready for testing** with pre-filled examples

### **Curl Commands**
Replace `localhost:8080` with `backendwizardstage1-production.up.railway.app` in any curl example above:
```bash
# Test production API
curl -X POST https://backendwizardstage1-production.up.railway.app/strings \
  -H "Content-Type: application/json" \
  -d '{"value": "test string"}'

curl "https://backendwizardstage1-production.up.railway.app/strings?word_count=1"
```

### **Browser Testing**
- Visit `https://backendwizardstage1-production.up.railway.app/strings` to see all stored strings
- Test filters: `https://backendwizardstage1-production.up.railway.app/strings?is_palindrome=true`

## **Quick Start Testing**

### **Interactive API Documentation**
The Swagger UI documentation is automatically accessible on both environments:

**🚀 Local Development:**
- **Documentation:** `http://localhost:8080/api-docs`
- **Start server:** `go run main.go` (if not running)

**🌐 Production API:**
- **Documentation:** `https://backendwizardstage1-production.up.railway.app/api-docs`
- **Always accessible** when the production app is live

### **Testing Endpoints (Both Environments)**
- **POST /strings** - Create: `{"value": "radar"}`
- **GET /strings?is_palindrome=true** - Filter palindromes
- **GET /strings/filter-by-natural-language?query=palindromic strings** - Natural language
- **DELETE /strings/{value}** - Delete strings

## Data Types

### Properties Object
```json
{
  "length": "integer - String length in characters",
  "is_palindrome": "boolean - Whether string reads same forwards/backwards",
  "unique_characters": "integer - Count of distinct characters",
  "word_count": "integer - Number of words (space-separated)",
  "sha256_hash": "string - SHA256 hash of the string",
  "character_frequency_map": "object - Character count mapping"
}
```

## API Documentation

### OpenAPI/Swagger Specification
A complete OpenAPI 3.0 specification is available in [`openapi.yaml`](openapi.yaml). This file can be used with:
- **Swagger UI** for interactive API documentation and testing
- **Postman** for importing API definitions
- **API clients** that support OpenAPI specifications

### Testing with Swagger UI

#### Option 1: Built-in API Documentation (Easiest)
**For Local Development (Default):**
1. **Start your API server:**
   ```bash
   go run main.go
   ```
   Your API should be running on `http://localhost:8080`

2. **Access the documentation directly:**
   - Open your browser and go to: `http://localhost:8080/api-docs`
   - The Swagger UI will load automatically with your API specification

3. **Test the endpoints:**
   - All endpoints are pre-configured and ready to test
   - Click on any endpoint (e.g., "POST /strings")
   - Click "Try it out"
   - Enter test data in the request body
   - Click "Execute" to send the request
   - View the response below

**For Production API:**
- Open your browser and go to: `https://backendwizardstage1-production.up.railway.app/api-docs`
- The Swagger UI will load automatically with your API specification

#### Option 2: Online Swagger Editor
1. **Start your API server:** `go run main.go`

2. **Open Swagger Editor:** Go to https://editor.swagger.io

3. **Import your OpenAPI spec:**
   - Click "File" → "Import File"
   - Select the `openapi.yaml` file from your project directory

4. **Configure the server URL:**
   - Click "Edit" → "Edit API Host"
   - Change the host to `localhost:8080`

#### Option 3: Local Swagger UI Setup
1. **Install Docker** (if not already installed)

2. **Run Swagger UI locally:**
   ```bash
   docker run -p 8081:8080 -e SWAGGER_JSON=/openapi.yaml -v $(pwd)/openapi.yaml:/openapi.yaml swaggerapi/swagger-ui
   ```

3. **Access Swagger UI:** Open http://localhost:8081

#### Option 4: Postman Import
1. **Open Postman**
2. **Import the OpenAPI spec:**
   - Click "Import" button
   - Select "Upload Files"
   - Choose `openapi.yaml`
   - Postman will create a collection with all endpoints
3. **Configure environment:**
   - Create a new environment variable: `baseUrl` = `http://localhost:8080`
4. **Test endpoints:** Each endpoint will have pre-filled examples

### Testing Workflow in Swagger UI

1. **Create test strings:**
   ```json
   {
     "value": "radar"
   }
   ```
   ```json
   {
     "value": "hello world"
   }
   ```

2. **Test listing with filters:**
   - Try `GET /strings?is_palindrome=true`
   - Try `GET /strings?min_length=5&word_count=1`

3. **Test natural language queries:**
   - Try `GET /strings/filter-by-natural-language?query=palindromic strings`
   - Try `GET /strings/filter-by-natural-language?query=strings containing a`

4. **Test retrieval and deletion:**
   - Use `GET /strings/{value}` to retrieve a created string
   - Use `DELETE /strings/{value}` to delete it

## Run locally

Requirements: Go 1.20+

```bash
git clone <repo>
cd <repo>
go mod tidy
go run main.go
