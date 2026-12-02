package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestServerInitialization tests creating a new MCP server.
func TestServerInitialization(t *testing.T) {
	input := bytes.NewBufferString("")
	output := bytes.NewBuffer([]byte{})

	server := NewServer("test", input, output)
	if server == nil {
		t.Fatal("server should not be nil")
	}

	if server.ProjectRoot != "test" {
		t.Errorf("expected ProjectRoot='test', got '%s'", server.ProjectRoot)
	}
}

// TestToolRegistration tests registering tools with the server.
func TestToolRegistration(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	tool := &MockTool{
		NameValue:        "test_tool",
		DescriptionValue: "A test tool",
		InputSchemaValue: map[string]any{
			"type": "object",
		},
	}

	err := server.RegisterTool(tool)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(server.tools) != 1 {
		t.Errorf("expected 1 tool registered, got %d", len(server.tools))
	}

	if server.tools["test_tool"] != tool {
		t.Error("tool not found in registry")
	}
}

// TestDuplicateToolRegistration tests that duplicate tool names are rejected.
func TestDuplicateToolRegistration(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	tool1 := &MockTool{NameValue: "duplicate"}
	tool2 := &MockTool{NameValue: "duplicate"}

	server.RegisterTool(tool1)
	err := server.RegisterTool(tool2)

	if err == nil {
		t.Fatal("expected error for duplicate tool name")
	}
}

// TestToolsListRequest tests the tools/list request (MCP protocol).
func TestToolsListRequest(t *testing.T) {
	input := bytes.NewBufferString("")
	output := bytes.NewBuffer([]byte{})

	server := NewServer("test", input, output)
	server.RegisterTool(&MockTool{
		NameValue:        "tool1",
		DescriptionValue: "First tool",
	})
	server.RegisterTool(&MockTool{
		NameValue:        "tool2",
		DescriptionValue: "Second tool",
	})

	// Build tools/list request
	request := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
	}

	response := server.handleRequest(t.Context(), request)

	// Verify response structure
	if response["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %v", response["jsonrpc"])
	}

	if response["id"] != 1 {
		t.Errorf("expected id=1, got %v", response["id"])
	}

	// Check result
	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatal("result should be a map")
	}

	toolsVal := result["tools"]
	if toolsVal == nil {
		t.Fatal("tools should be present in result")
	}

	tools, ok := toolsVal.([]map[string]any)
	if !ok {
		// Try converting from []any
		toolsIface, ok := toolsVal.([]any)
		if !ok {
			t.Fatalf("tools should be an array, got %T", toolsVal)
		}
		if len(toolsIface) != 2 {
			t.Errorf("expected 2 tools, got %d", len(toolsIface))
		}
		return
	}

	if len(tools) != 2 {
		t.Errorf("expected 2 tools, got %d", len(tools))
	}
}

// TestCallToolRequest tests calling a specific tool.
func TestCallToolRequest(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	mockTool := &MockTool{
		NameValue:        "echo",
		DescriptionValue: "Echo tool",
		CallFunc: func(ctx context.Context, args map[string]any) (any, error) {
			return map[string]any{
				"echo": args["message"],
			}, nil
		},
	}

	server.RegisterTool(mockTool)

	// Build call request
	request := map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "echo",
			"arguments": map[string]any{"message": "hello"},
		},
	}

	response := server.handleRequest(t.Context(), request)

	// Verify success response
	if response["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %v", response["jsonrpc"])
	}

	if response["id"] != 2 {
		t.Errorf("expected id=2, got %v", response["id"])
	}

	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatal("result should be a map")
	}

	// MCP protocol wraps tool results in content array
	content, ok := result["content"].([]map[string]any)
	if !ok {
		t.Fatal("result should have content array")
	}

	if len(content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(content))
	}

	if content[0]["type"] != "text" {
		t.Errorf("expected content type='text', got %v", content[0]["type"])
	}

	// The text field contains JSON-encoded tool result
	textContent, ok := content[0]["text"].(string)
	if !ok {
		t.Fatal("content text should be a string")
	}

	// Parse the JSON text to verify the echo value
	var parsed map[string]any
	if err := json.Unmarshal([]byte(textContent), &parsed); err != nil {
		t.Fatalf("failed to parse content text as JSON: %v", err)
	}

	if parsed["echo"] != "hello" {
		t.Errorf("expected echo='hello', got %v", parsed["echo"])
	}
}

// TestCallNonexistentTool tests calling a tool that doesn't exist.
func TestCallNonexistentTool(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	request := map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "nonexistent",
		},
	}

	response := server.handleRequest(t.Context(), request)

	// Should return error
	if _, hasError := response["error"]; !hasError {
		t.Error("expected error response for nonexistent tool")
	}
}

// TestInitializeRequest tests the initialize request (MCP protocol).
func TestInitializeRequest(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	request := map[string]any{
		"jsonrpc": "2.0",
		"id":      0,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo": map[string]any{
				"name":    "Claude",
				"version": "3.5",
			},
		},
	}

	response := server.handleRequest(t.Context(), request)

	// Verify response
	if response["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc=2.0, got %v", response["jsonrpc"])
	}

	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatal("result should be a map")
	}

	// Should have serverInfo
	serverInfo, ok := result["serverInfo"].(map[string]any)
	if !ok {
		t.Fatal("server_info should be a map")
	}

	if serverInfo["name"] != "ayida" {
		t.Errorf("expected name='ayida', got %v", serverInfo["name"])
	}
	if serverInfo["version"] != "dev" {
		t.Errorf("unset version = %v, want dev", serverInfo["version"])
	}

	// The handshake reports the build's version, not a constant.
	server.Version = "1.2.3"
	info := server.handleRequest(t.Context(), request)["result"].(map[string]any)["serverInfo"].(map[string]any)
	if info["version"] != "1.2.3" {
		t.Errorf("version = %v, want 1.2.3", info["version"])
	}
}

// TestInvalidRequest tests handling invalid requests.
func TestInvalidRequest(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	// Request missing required fields
	request := map[string]any{
		"jsonrpc": "2.0",
		// missing id
		"method": "some_method",
	}

	response := server.handleRequest(t.Context(), request)

	// Should return error
	if _, hasError := response["error"]; !hasError {
		t.Error("expected error response for invalid request")
	}
}

// TestJSONParsing tests parsing JSON-RPC requests from stdin.
func TestJSONParsing(t *testing.T) {
	jsonData := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	input := bytes.NewBufferString(jsonData + "\n")

	// Parse request
	req := make(map[string]any)
	decoder := json.NewDecoder(input)
	err := decoder.Decode(&req)

	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if req["method"] != "tools/list" {
		t.Errorf("expected method='tools/list', got %v", req["method"])
	}
}

// TestResponseWriting tests writing JSON-RPC responses to stdout.
func TestResponseWriting(t *testing.T) {
	input := bytes.NewBufferString("")
	output := bytes.NewBuffer([]byte{})

	server := NewServer("test", input, output)

	response := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]any{
			"key": "value",
		},
	}

	err := server.writeResponse(response)
	if err != nil {
		t.Fatalf("failed to write response: %v", err)
	}

	// Verify output contains JSON
	outputStr := output.String()
	if outputStr == "" {
		t.Fatal("output should not be empty")
	}

	// Parse response to verify it's valid JSON
	var parsedResp map[string]any
	decoder := json.NewDecoder(bytes.NewBufferString(outputStr))
	err = decoder.Decode(&parsedResp)
	if err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if parsedResp["id"] != float64(1) { // JSON decodes numbers as float64
		t.Errorf("expected id=1, got %v", parsedResp["id"])
	}
}

// TestErrorResponse tests error response format (MCP spec).
func TestErrorResponse(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))

	response := server.errorResponse(42, -32600, "Invalid Request", nil)

	if response["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc=2.0")
	}

	if response["id"] != 42 {
		t.Errorf("expected id=42, got %v", response["id"])
	}

	errorObj, ok := response["error"].(map[string]any)
	if !ok {
		t.Fatal("error should be a map")
	}

	if errorObj["code"] != -32600 {
		t.Errorf("expected code=-32600, got %v", errorObj["code"])
	}

	if errorObj["message"] != "Invalid Request" {
		t.Errorf("expected message='Invalid Request', got %v", errorObj["message"])
	}
}

// Mock implementations for testing

type MockTool struct {
	NameValue        string
	DescriptionValue string
	InputSchemaValue map[string]any
	CallFunc         func(ctx context.Context, args map[string]any) (any, error)
}

func (m *MockTool) Name() string {
	return m.NameValue
}

func (m *MockTool) Description() string {
	return m.DescriptionValue
}

func (m *MockTool) InputSchema() map[string]any {
	if m.InputSchemaValue != nil {
		return m.InputSchemaValue
	}
	return map[string]any{"type": "object"}
}

func (m *MockTool) Call(ctx context.Context, args map[string]any) (any, error) {
	if m.CallFunc != nil {
		return m.CallFunc(ctx, args)
	}
	return nil, nil
}

// TestInitializeInstructions is feature 017 R3: the handshake points a client
// at the schema tool before its first edit.
func TestInitializeInstructions(t *testing.T) {
	server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))
	response := server.handleRequest(t.Context(), map[string]any{"jsonrpc": "2.0", "id": 0, "method": "initialize"})
	result, _ := response["result"].(map[string]any)
	text, _ := result["instructions"].(string)
	for _, want := range []string{"`schema`", "`external`", "`preview: true`"} {
		if !strings.Contains(text, want) {
			t.Errorf("instructions %q do not mention %s", text, want)
		}
	}
	if n := len(strings.Fields(text)); n >= 80 {
		t.Errorf("instructions are %d words, want under 80", n)
	}
}

// TestCallToolRefusesUnknownArguments is issue #22: a tool whose schema
// declares additionalProperties false refuses an argument it does not define,
// naming it and the arguments it accepts, and never runs.
func TestCallToolRefusesUnknownArguments(t *testing.T) {
	t.Parallel()
	strict := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"kind": map[string]any{"type": "string"}, "limit": map[string]any{"type": "integer"}},
		"additionalProperties": false,
	}
	tests := []struct {
		name      string
		schema    map[string]any
		args      map[string]any
		wantError []string // substrings of the error message; nil means the call succeeds
	}{
		{"one unknown", strict, map[string]any{"kind": "elements", "tag": "edge"},
			[]string{`unknown argument "tag"`, "q accepts kind, limit"}},
		{"several unknown, sorted", strict, map[string]any{"technology": "x", "bogus": 1},
			[]string{`unknown arguments "bogus", "technology"`}},
		{"declared only", strict, map[string]any{"kind": "elements", "limit": 3}, nil},
		{"no arguments", strict, nil, nil},
		{"schema allows extras", map[string]any{"type": "object"}, map[string]any{"anything": true}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := NewServer("test", bytes.NewBufferString(""), bytes.NewBuffer([]byte{}))
			called := false
			if err := server.RegisterTool(&MockTool{NameValue: "q", InputSchemaValue: tt.schema,
				CallFunc: func(context.Context, map[string]any) (any, error) { called = true; return "ok", nil }}); err != nil {
				t.Fatal(err)
			}
			params := map[string]any{"name": "q"}
			if tt.args != nil {
				params["arguments"] = tt.args
			}
			response := server.handleRequest(t.Context(), map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": params})

			errObj, isError := response["error"].(map[string]any)
			if tt.wantError == nil {
				if isError || !called {
					t.Fatalf("want the tool to run, got error %v", errObj)
				}
				return
			}
			if !isError {
				t.Fatalf("want an error, got %v", response)
			}
			if called {
				t.Error("the tool ran despite an unknown argument")
			}
			if errObj["code"] != -32602 {
				t.Errorf("code = %v, want -32602", errObj["code"])
			}
			msg, _ := errObj["message"].(string)
			for _, want := range tt.wantError {
				if !strings.Contains(msg, want) {
					t.Errorf("message %q does not contain %q", msg, want)
				}
			}
		})
	}
}
