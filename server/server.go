package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

type HttpRequest struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    string
}

func main() {
	PORT := "8080"
	listener, err := net.Listen("tcp", ":"+PORT)

	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	defer listener.Close()
	fmt.Printf("[DEBUG] Server is listening on port %s - http://localhost:%s\n\n", PORT, PORT)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("[ERROR] Error accepting the connection: ", err)
		}

		fmt.Printf("[DEBUG] Accepted connection from %s\n\n", conn.RemoteAddr())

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
			fmt.Println("[ERROR] Error reading from connection: ", err)
			break
		}

	}

	request := reqBuf.String()

	parsed := parseRequest(request)
	fmt.Printf("[DEBUG] Parsed request: %+v\n", parsed)

	_, err := conn.Write(buildResponse("Hello world"))

	if err != nil {
		fmt.Println("[ERROR] Error writing to output connection buffer: ", err)
	}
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
	for _, m := range allowedMethods {
		if method == m {
			return method, path
		}
	}
	return "", ""
}

func buildResponse(message string) []byte {
	response := ""
	response += "HTTP/1.1 200 OK\r\n"
	response += "Content-Type: text/plain; charset=utf-8\r\n"
	response += fmt.Sprintf("Content-Length: %d\r\n", len(message))
	response += "\r\n"
	response += message
	return []byte(response)
}
