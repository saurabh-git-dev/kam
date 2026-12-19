//go:build e2e

// Package mcp holds answers of kam's MCP endpoint to JSON-RPC 2.0 and to the Model Context Protocol, revision
// 2025-11-25 (Basic: Messages; Lifecycle; Transports: Streamable HTTP; Server: Tools; Authorization).
package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"regexp"
	"strings"

	"kam/test/harness/check"
)

const Path = "/mcp"

type Checker struct{}

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

func (Checker) Check(e check.Exchange) []string {
	path, _, _ := strings.Cut(e.Path, "?")
	if path != Path {
		return nil
	}
	if e.Status == 401 {
		// Authorization, "Protected Resource Metadata Discovery Requirements": kam uses resource_metadata in the
		// challenge, so every 401 must carry it.
		if challenge := e.Header.Get("WWW-Authenticate"); !strings.HasPrefix(challenge, "Bearer") || !strings.Contains(challenge, "resource_metadata=") {
			return []string{fmt.Sprintf("a 401 from MCP must have a Bearer challenge with resource_metadata, not %q (MCP Authorization)", challenge)}
		}
		return nil
	}
	if e.Method != "POST" {
		// Transports, "Listening for Messages from the Server": GET is text/event-stream or 405; DELETE may be 405.
		if e.Status != 405 && !strings.HasPrefix(e.Header.Get("Content-Type"), "text/event-stream") {
			return []string{fmt.Sprintf("%s on MCP must open a stream or answer 405, not %d (MCP Transports)", e.Method, e.Status)}
		}
		return nil
	}
	var request message
	readable := json.Unmarshal(e.Request, &request) == nil
	if readable && request.ID == nil && request.Method != "" {
		// Transports, "Sending Messages to the Server": an accepted notification gets 202 Accepted with no body.
		if e.Status == 202 && len(e.Body) > 0 {
			return []string{"a notification must be answered 202 with no body (MCP Transports)"}
		}
		if e.Status != 202 && e.Status < 400 {
			return []string{fmt.Sprintf("a notification must be answered 202, or an error status, not %d (MCP Transports)", e.Status)}
		}
		return nil
	}
	if e.Status >= 400 && len(e.Body) == 0 {
		return nil
	}
	kind, _, _ := mime.ParseMediaType(e.Header.Get("Content-Type"))
	if kind != "application/json" {
		// kam answers with JSON only, never a stream; MCP allows both.
		return []string{fmt.Sprintf("content type %q, want application/json (MCP Transports)", kind)}
	}
	var answer message
	if err := json.Unmarshal(e.Body, &answer); err != nil {
		return []string{"the answer is not one JSON-RPC object: " + err.Error()}
	}
	return checkAnswer(request, readable, answer, e.Status)
}

func checkAnswer(request message, readable bool, answer message, status int) []string {
	var problems []string
	if answer.JSONRPC != "2.0" {
		problems = append(problems, fmt.Sprintf(`jsonrpc %q, want "2.0" (JSON-RPC 2.0 §5)`, answer.JSONRPC))
	}
	hasResult, hasError := answer.Result != nil, answer.Error != nil
	if hasResult == hasError {
		return append(problems, "an answer must have exactly one of result and error (JSON-RPC 2.0 §5)")
	}
	// The id is the request's; null only when the request's id could not be read (JSON-RPC 2.0 §5, MCP Messages).
	if string(answer.ID) == "null" || answer.ID == nil {
		if readable && request.ID != nil && status < 400 {
			problems = append(problems, "the answer's id is null, but the request's could be read (JSON-RPC 2.0 §5)")
		}
	} else if readable && !bytes.Equal(compact(answer.ID), compact(request.ID)) {
		problems = append(problems, fmt.Sprintf("id %s is not the request's %s (JSON-RPC 2.0 §5)", answer.ID, request.ID))
	}
	if hasError {
		var failure struct {
			Code    *float64 `json:"code"`
			Message *string  `json:"message"`
		}
		if json.Unmarshal(answer.Error, &failure) != nil || failure.Code == nil || failure.Message == nil || *failure.Code != float64(int(*failure.Code)) {
			problems = append(problems, "error must have an integer code and a string message (JSON-RPC 2.0 §5.1)")
		}
		return problems
	}
	switch request.Method {
	case "initialize":
		problems = append(problems, checkInitialize(answer.Result)...)
	case "tools/list":
		problems = append(problems, checkTools(answer.Result)...)
	case "tools/call":
		problems = append(problems, checkCall(answer.Result)...)
	}
	return problems
}

func checkInitialize(raw json.RawMessage) []string {
	var result struct {
		ProtocolVersion string         `json:"protocolVersion"`
		Capabilities    map[string]any `json:"capabilities"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return []string{"initialize: the result is not the InitializeResult shape: " + err.Error()}
	}
	var problems []string
	if result.ProtocolVersion == "" {
		problems = append(problems, "initialize: protocolVersion is required (MCP Lifecycle)")
	}
	if result.Capabilities == nil {
		problems = append(problems, "initialize: capabilities is required (MCP Lifecycle)")
	} else if _, ok := result.Capabilities["tools"]; !ok {
		problems = append(problems, "initialize: a server with tools must declare the tools capability (MCP Tools)")
	}
	if result.ServerInfo.Name == "" || result.ServerInfo.Version == "" {
		problems = append(problems, "initialize: serverInfo needs name and version (MCP schema, Implementation)")
	}
	return problems
}

var toolName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

func checkTools(raw json.RawMessage) []string {
	var result struct {
		Tools []struct {
			Name        string         `json:"name"`
			InputSchema map[string]any `json:"inputSchema"`
			Annotations any            `json:"annotations"`
		} `json:"tools"`
		NextCursor *string `json:"nextCursor"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || result.Tools == nil {
		return []string{"tools/list: the result needs a tools array (MCP Tools)"}
	}
	var problems []string
	seen := map[string]bool{}
	for i, tool := range result.Tools {
		if !toolName.MatchString(tool.Name) {
			problems = append(problems, fmt.Sprintf("tools/list: tool %d name %q should be 1-128 of A-Z a-z 0-9 _ - . (MCP Tools, Tool Names)", i, tool.Name))
		}
		if seen[tool.Name] {
			problems = append(problems, "tools/list: the name "+tool.Name+" is there twice")
		}
		seen[tool.Name] = true
		if tool.InputSchema == nil || tool.InputSchema["type"] != "object" {
			problems = append(problems, "tools/list: "+tool.Name+" needs an inputSchema of type object (MCP Tools)")
		}
		if _, ok := tool.Annotations.(map[string]any); tool.Annotations != nil && !ok {
			problems = append(problems, "tools/list: "+tool.Name+" annotations must be an object (MCP Tools)")
		}
	}
	return problems
}

func checkCall(raw json.RawMessage) []string {
	var result struct {
		Content []map[string]any `json:"content"`
		IsError any              `json:"isError"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || result.Content == nil {
		return []string{"tools/call: the result needs a content array (MCP Tools)"}
	}
	var problems []string
	if _, ok := result.IsError.(bool); result.IsError != nil && !ok {
		problems = append(problems, "tools/call: isError must be a boolean (MCP Tools)")
	}
	needs := map[string][]string{"text": {"text"}, "image": {"data", "mimeType"}, "audio": {"data", "mimeType"}, "resource_link": {"uri", "name"}, "resource": {"resource"}}
	for i, item := range result.Content {
		kind, _ := item["type"].(string)
		fields, known := needs[kind]
		if !known {
			problems = append(problems, fmt.Sprintf("tools/call: content %d has type %q, which MCP doesn't have (MCP Tools, Tool Result)", i, kind))
			continue
		}
		for _, field := range fields {
			if _, ok := item[field]; !ok {
				problems = append(problems, fmt.Sprintf("tools/call: %s content %d needs %s (MCP Tools, Tool Result)", kind, i, field))
			}
		}
	}
	return problems
}

func compact(raw json.RawMessage) []byte {
	var out bytes.Buffer
	if json.Compact(&out, raw) != nil {
		return raw
	}
	return out.Bytes()
}
