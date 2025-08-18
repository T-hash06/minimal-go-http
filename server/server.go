package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type HttpRequest struct {
	Method   string
	Path     string
	RawQuery string
	Headers  map[string]string
	Body     string
}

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

func init() {

	RegisterEndpoint("GET", "/api/ping", func(req HttpRequest) []byte {
		body := []byte("Pong\n")
		headers := map[string]string{"Content-Type": "text/plain; charset=utf-8"}
		return buildResponse(200, "OK", headers, body)
	})

	RegisterEndpoint("GET", "/api/contacts", func(req HttpRequest) []byte {
		contacts := GetContacts()
		data, err := json.Marshal(contacts)
		if err != nil {
			return buildResponse(500, "Internal Server Error", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("500 Internal Server Error"))
		}
		headers := map[string]string{"Content-Type": "application/json; charset=utf-8"}
		return buildResponse(200, "OK", headers, data)
	})

	RegisterEndpoint("POST", "/api/contacts", func(req HttpRequest) []byte {
		// accept JSON body with fields matching Contact (Name, Phone, Email, Tag)
		var newContact Contact
		if err := json.Unmarshal([]byte(req.Body), &newContact); err != nil {
			// try to accept payload that uses `tag` instead of `Label`
			var alt map[string]string
			if err2 := json.Unmarshal([]byte(req.Body), &alt); err2 == nil {
				newContact.Name = alt["name"]
				newContact.Phone = alt["phone"]
				newContact.Email = alt["email"]
				newContact.Tag = alt["tag"]
			} else {
				return buildResponse(400, "Bad Request", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("400 Bad Request"))
			}
		}

		// generate a simple id if not present
		if newContact.Id == "" {
			newContact.Id = fmt.Sprintf("id-%d", time.Now().UnixNano())
		}

		AddContact(newContact)

		data, _ := json.Marshal(newContact)
		headers := map[string]string{"Content-Type": "application/json; charset=utf-8"}
		return buildResponse(201, "Created", headers, data)
	})

	RegisterEndpoint("DELETE", "/api/contacts", func(req HttpRequest) []byte {
		// parse query string for id
		id := ""
		if req.RawQuery != "" {
			vals, _ := url.ParseQuery(req.RawQuery)
			id = vals.Get("id")
		}
		if id == "" {
			return buildResponse(400, "Bad Request", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte("400 Bad Request: missing id"))
		}
		DeleteContact(id)
		return buildResponse(204, "No Content", map[string]string{"Content-Type": "text/plain; charset=utf-8"}, []byte(""))
	})
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	var reqBuf bytes.Buffer
	tmp := make([]byte, 8128)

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

	// Try endpoint dispatch first
	if resp, ok := HandleEndpoint(parsed); ok {
		_, err := conn.Write(resp)
		if err != nil {
			logger.Errorf("Error writing endpoint response: %v", err)
		}
		return
	}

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
	method, path, rawQuery := parseRequestLine(requestLine)
	parsedRequest.Method = method
	parsedRequest.Path = path
	parsedRequest.RawQuery = rawQuery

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

func parseRequestLine(requestLine string) (string, string, string) {
	allowedMethods := []string{"GET", "POST", "PUT", "DELETE"}

	parts := strings.Split(requestLine, " ")

	if len(parts) < 2 {
		return "", "", ""
	}

	method := parts[0]
	rawPath := parts[1]
	path := rawPath
	rawQuery := ""
	if idx := strings.Index(rawPath, "?"); idx != -1 {
		path = rawPath[:idx]
		rawQuery = rawPath[idx+1:]
	}
	if slices.Contains(allowedMethods, method) {
		return method, path, rawQuery
	}
	return "", "", ""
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
