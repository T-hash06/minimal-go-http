package main

import "strings"

type EndpointHandler func(req HttpRequest) []byte

var endpoints = map[string]map[string]EndpointHandler{}

func init() {
	logger.Infof("Initializing endpoints")
}

func RegisterEndpoint(rawMethod, path string, handler EndpointHandler) {
	if rawMethod == "" || path == "" || handler == nil {
		return
	}

	method := strings.ToUpper(rawMethod)
	if _, ok := endpoints[method]; !ok {
		endpoints[method] = map[string]EndpointHandler{}
	}
	endpoints[method][path] = handler
}

func HandleEndpoint(req HttpRequest) ([]byte, bool) {
	if req.Method == "" || req.Path == "" {
		return nil, false
	}

	method := strings.ToUpper(req.Method)
	if mp, ok := endpoints[method]; ok {
		if h, ok2 := mp[req.Path]; ok2 {
			return h(req), true
		}
	}
	return nil, false
}
