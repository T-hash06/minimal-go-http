package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type HttpRequest struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    string
}

// Small leveled logger used by the server. It's intentionally minimal and
// dependency-free so it's easy to read and modify for the lab.
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	ERROR
)

type Logger struct {
	level LogLevel
	dbg   *log.Logger
	inf   *log.Logger
	err   *log.Logger
}

func NewLogger(level LogLevel) *Logger {
	flags := log.LstdFlags | log.Lmicroseconds
	return &Logger{
		level: level,
		dbg:   log.New(os.Stdout, "[DEBUG] ", flags),
		inf:   log.New(os.Stdout, "[INFO]  ", flags),
		err:   log.New(os.Stderr, "[ERROR] ", flags),
	}
}

func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.level <= DEBUG {
		l.dbg.Printf(format, v...)
	}
}

func (l *Logger) Infof(format string, v ...interface{}) {
	if l.level <= INFO {
		l.inf.Printf(format, v...)
	}
}

func (l *Logger) Errorf(format string, v ...interface{}) {
	if l.level <= ERROR {
		l.err.Printf(format, v...)
	}
}

func (l *Logger) Fatalf(format string, v ...interface{}) {
	l.err.Fatalf(format, v...)
}

// package-level logger (change level here if desired)
var logger = NewLogger(DEBUG)

func main() {
	PORT := "8080"
	listener, err := net.Listen("tcp", ":"+PORT)

	if err != nil {
		logger.Errorf("Error starting server: %v", err)
		return
	}

	defer listener.Close()
	logger.Infof("Server is listening on port %s - http://localhost:%s", PORT, PORT)

	for {
		conn, err := listener.Accept()
		if err != nil {
			logger.Errorf("Error accepting the connection: %v", err)
		}

		logger.Debugf("Accepted connection from %s", conn.RemoteAddr())

		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	var reqBuf bytes.Buffer
	tmp := make([]byte, 4096)

	for {

		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		n, err := conn.Read(tmp)
		if n > 0 {
			_, _ = reqBuf.Write(tmp[:n])
		}
		if err != nil {

			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				break
			}
			if err == io.EOF {
				break
			}
			logger.Errorf("Error reading from connection: %v", err)
			break
		}

	}

	request := reqBuf.String()

	parsed := parseRequest(request)

	reqPath := parsed.Path
	if reqPath == "" {
		reqPath = "/"
	}

	resp := servePublicFile(reqPath)

	_, err := conn.Write(resp)
	if err != nil {
		logger.Errorf("Error writing to output connection buffer: %v", err)
	}
}

func servePublicFile(requestPath string) []byte {

	if requestPath == "/" || requestPath == "" {
		requestPath = "/index.html"
	}

	cleanPath := filepath.Clean(requestPath)
	cleanPath = strings.TrimPrefix(cleanPath, "/")

	publicDir := "public"
	fullPath := filepath.Join(publicDir, cleanPath)

	absPublic, err := filepath.Abs(publicDir)
	if err != nil {
		return buildResponse(500, "Internal Server Error", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("500 Internal Server Error"))
	}
	absFull, err := filepath.Abs(fullPath)
	if err != nil {
		return buildResponse(404, "Not Found", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("404 Not Found"))
	}
	if !strings.HasPrefix(absFull, absPublic) {
		return buildResponse(403, "Forbidden", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("403 Forbidden"))
	}

	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return buildResponse(404, "Not Found", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("404 Not Found"))
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return buildResponse(500, "Internal Server Error", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("500 Internal Server Error"))
	}

	fileType := mime.TypeByExtension(filepath.Ext(fullPath))
	if fileType == "" {
		fileType = http.DetectContentType(data)
	}

	headers := map[string]string{
		"Content-Type": fileType,
	}

	return buildResponse(200, "OK", headers, data)
}

func parseRequest(request string) HttpRequest {
	lines := strings.Split(request, "\r\n")
	parsedRequest := HttpRequest{
		Headers: make(map[string]string),
		Body:    "",
	}

	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return parsedRequest
	}

	requestLine := lines[0]
	method, path := parseRequestLine(requestLine)
	parsedRequest.Method = method
	parsedRequest.Path = path

	i := 1
	for ; i < len(lines); i++ {
		line := lines[i]
		if line == "" {

			i++
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			parsedRequest.Headers[key] = value
		}
	}

	if i < len(lines) {
		parsedRequest.Body = strings.Join(lines[i:], "\r\n")
	}

	return parsedRequest
}

func parseRequestLine(requestLine string) (string, string) {
	allowedMethods := []string{"GET", "POST", "PUT", "DELETE"}

	parts := strings.Split(requestLine, " ")

	if len(parts) < 2 {
		return "", ""
	}

	method := parts[0]
	path := parts[1]
	if slices.Contains(allowedMethods, method) {
		return method, path
	}
	return "", ""
}

func buildResponse(statusCode int, statusText string, headers map[string]string, body []byte) []byte {
	var buffer bytes.Buffer

	buffer.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, statusText))

	if headers == nil {
		headers = make(map[string]string)
	}

	if _, ok := headers["Content-Length"]; !ok {
		headers["Content-Length"] = fmt.Sprintf("%d", len(body))
	}

	if _, ok := headers["Content-Type"]; !ok {
		headers["Content-Type"] = "application/octet-stream"
	}

	for headerKey, headerValue := range headers {
		buffer.WriteString(fmt.Sprintf("%s: %s\r\n", headerKey, headerValue))
	}

	buffer.WriteString("\r\n")
	buffer.Write(body)

	return buffer.Bytes()
}
