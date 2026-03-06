package api

import (
	"net/http"
	"path/filepath"
	"resume-pilot/internal/parser"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UploadResumeHandler(c *gin.Context) {
	// get the file from the request
	file, header, err := c.Request.FormFile("resume")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided. Use field name: resume"})
		return
	}
	defer file.Close()

	// validate the file extension
	ext := filepath.Ext(header.Filename)
	if ext != ".pdf" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only PDF files are accepted"})
		return
	}

	// validate file size
	if header.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File too large. Max size is 10MB"})
		return
	}

	// generate a unique session ID
	sessionId := uuid.New().String()

	// save file to uploads/
	savePath := filepath.Join("uploads", sessionId+".pdf")
	if err := c.SaveUploadedFile(header, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// extract text from the saved PDF
	text, err := parser.ExtractTextFromPdf(savePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read PDF: " + err.Error()})
		return
	}

	// check we actually got text
	if len(text) < 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not extract text. Your PDF may be image-based. Please use a text-based PDF."})
		return
	}

	// return success
	c.JSON(http.StatusOK, gin.H{
		"session_id":  sessionId,
		"resume_text": text,
		"char_count":  len(text),
		"filename":    header.Filename,
	})
}
