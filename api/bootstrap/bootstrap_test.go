package bootstrap

import (
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gotest.tools/assert"
)

func TestSetupRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test/alive", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "pong", w.Body.String())
}

func TestProviderBooksRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/provider/books", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestProviderBookRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/provider/book?provider=wanku&id=3315", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestBooksRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/books/detail", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestBookRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/books/book?id=045df0e0-7aab-4976-878d-cac51a9114ea", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestChaptersRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/books/chapters?book_id=045df0e0-7aab-4976-878d-cac51a9114ea", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestChapterRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/books/chapter?id=ffc07417-5ca1-4363-b790-1f7645bc6724", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestProvidersRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/provider/providers", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}

func TestChangeBookStatusRouter(t *testing.T) {
	server := gin.Default()

	SetupServer(server)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/books/status?id=045df0e0-7aab-4976-878d-cac51a9114ea&status=1", nil)
	server.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	log.Println(w.Body.String())
}
