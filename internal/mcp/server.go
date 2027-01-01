// Package mcp serves tools to an AI app over the Model Context Protocol:
// JSON-RPC messages, one per line, read from the app and answered on one
// stream (https://modelcontextprotocol.io).
//
// It speaks the protocol's current form, where every request names its
// version, and the earlier one, which opens with a handshake. It covers what a
// server with a fixed set of read-only tools needs, and no more.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
)

// versions are the protocol versions served, newest first.
var versions = []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// The first version without a handshake, and the newest with one. Versions are
// dates, so they compare as text.
const (
	noHandshake     = "2026-07-28"
	latestHandshake = "2025-11-25"
)

// The names requests and results carry their protocol details under.
const (
	metaVersion      = "io.modelcontextprotocol/protocolVersion"
	metaCapabilities = "io.modelcontextprotocol/clientCapabilities"
	metaServerInfo   = "io.modelcontextprotocol/serverInfo"
)

// JSON-RPC's error codes, and MCP's own for a version not served.
const (
	codeParse              = -32700
	codeInvalidRequest     = -32600
	codeMethodNotFound     = -32601
	codeInvalidParams      = -32602
	codeUnsupportedVersion = -32022
)

// cacheMillis is how long an app may keep the list of tools. It changes only
// with witr's version, and so with the process.
const cacheMillis = 3600000

// Tool is something the app can ask for.
type Tool struct {
	Name        string
	Title       string
	Description string
	// InputSchema is the JSON Schema of the tool's arguments.
	InputSchema any
	// Call answers one use of the tool, given its arguments as a JSON object.
	// ctx is done once the app cancels it: nobody reads the answer then.
	Call func(ctx context.Context, args json.RawMessage) Answer
}

// Answer is what a tool says. Failed marks a tool that couldn't do its work,
// so that the app's model can correct itself; finding nothing isn't one.
type Answer struct {
	Text   string
	Failed bool
}

// Server serves Tools, all of which only read.
type Server struct {
	Name    string
	Version string
	// Instructions tell the app's model how to use the tools together.
	Instructions string
	Tools        []Tool
}

// maxWaiting is how many tool calls may wait for the one being answered
// before the server stops reading further messages.
const maxWaiting = 64

// Serve answers the messages in reads until it ends, then finishes the calls
// it already read. Tools answer one call at a time, in the order asked; what
// needs no tool is answered at once, so an app checking that the server is
// alive isn't kept waiting by a slow call.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	c := &conn{server: s, out: out, calls: map[string]*call{}}
	work := make(chan func(), maxWaiting)
	var worker sync.WaitGroup
	worker.Go(func() {
		for f := range work {
			f()
		}
	})
	r := bufio.NewReader(in)
	var err error
	for err == nil {
		var line []byte
		line, err = r.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			c.receive(line, work)
		}
	}
	close(work)
	worker.Wait()
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return errors.Join(err, c.writeErr)
}

// conn is one app's connection.
type conn struct {
	server *Server

	writeMu  sync.Mutex
	out      io.Writer
	writeErr error

	callsMu sync.Mutex
	calls   map[string]*call // waiting or running, by request ID
}

// call is a tool call the app may cancel before it's answered.
type call struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// message is one JSON-RPC message.
type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"` // nil only with Error
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func invalidParams(format string, args ...any) *rpcError {
	return &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf(format, args...)}
}

// receive answers one line, or hands it to work when a tool must. A line may
// hold a list of messages, answered with a list: 2025-03-26 allowed it.
func (c *conn) receive(line []byte, work chan<- func()) {
	if line[0] != '[' {
		if answer := c.take(line); answer != nil {
			if answer.tool {
				work <- func() { c.write(answer.get()) }
			} else {
				c.write(answer.get())
			}
		}
		return
	}
	var list []json.RawMessage
	if err := json.Unmarshal(line, &list); err != nil {
		c.write(&response{Error: &rpcError{Code: codeParse, Message: "invalid JSON"}})
		return
	}
	if len(list) == 0 {
		c.write(&response{Error: &rpcError{Code: codeInvalidRequest, Message: "an empty list of messages"}})
		return
	}
	var answers []*pending
	for _, m := range list {
		if answer := c.take(m); answer != nil {
			answers = append(answers, answer)
		}
	}
	work <- func() {
		var all []*response
		for _, answer := range answers {
			if r := answer.get(); r != nil {
				all = append(all, r)
			}
		}
		if len(all) > 0 {
			c.write(all)
		}
	}
}

// pending is the answer to one request: get makes it, nil when the request
// was cancelled, and tool says that takes a tool.
type pending struct {
	tool bool
	get  func() *response
}

func answered(id json.RawMessage, result map[string]any, err *rpcError) *pending {
	r := &response{ID: id, Error: err}
	if err == nil {
		r.Result = result
	}
	return &pending{get: func() *response { return r }}
}

// take reads one message. It returns nil for one that gets no answer: a
// notification, or an answer to a request this server never makes.
func (c *conn) take(raw json.RawMessage) *pending {
	var m message
	if err := json.Unmarshal(raw, &m); err != nil {
		if json.Valid(raw) {
			return answered(nil, nil, &rpcError{Code: codeInvalidRequest, Message: "not a JSON-RPC message"})
		}
		return answered(nil, nil, &rpcError{Code: codeParse, Message: "invalid JSON"})
	}
	switch {
	case m.ID == nil && m.Method != "":
		c.notified(m)
		return nil
	case m.Method == "" && (m.Result != nil || m.Error != nil):
		return nil
	case !validID(m.ID):
		return answered(nil, nil, &rpcError{Code: codeInvalidRequest, Message: "a request's id must be a string or a number"})
	case m.JSONRPC != "2.0" || m.Method == "":
		return answered(m.ID, nil, &rpcError{Code: codeInvalidRequest, Message: "not a JSON-RPC 2.0 request"})
	}
	return c.request(m)
}

func validID(id json.RawMessage) bool {
	return len(id) > 0 && (id[0] == '"' || id[0] == '-' || id[0] >= '0' && id[0] <= '9')
}

// notified handles a message that wants no answer. Only a cancelled request
// matters here.
func (c *conn) notified(m message) {
	if m.Method != "notifications/cancelled" {
		return
	}
	var p struct {
		RequestID json.RawMessage `json:"requestId"`
	}
	if json.Unmarshal(m.Params, &p) != nil {
		return
	}
	c.callsMu.Lock()
	defer c.callsMu.Unlock()
	if waiting := c.calls[string(p.RequestID)]; waiting != nil {
		waiting.cancel()
	}
}

// params is what requests carry that this server reads.
type params struct {
	Meta            map[string]json.RawMessage `json:"_meta"`
	ProtocolVersion string                     `json:"protocolVersion"` // initialize
	Name            string                     `json:"name"`            // tools/call
	Arguments       json.RawMessage            `json:"arguments"`       // tools/call
}

func (c *conn) request(m message) *pending {
	s := c.server
	var p params
	if len(m.Params) > 0 {
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return answered(m.ID, nil, invalidParams("invalid params: %v", err))
		}
	}
	current, bad := usesNoHandshake(p.Meta)
	if bad != nil {
		return answered(m.ID, nil, bad)
	}
	// Each form of the protocol has methods the other lacks.
	switch {
	case m.Method == "initialize" && !current:
		return answered(m.ID, s.initialize(p.ProtocolVersion), nil)
	case m.Method == "ping" && !current:
		return answered(m.ID, map[string]any{}, nil)
	case m.Method == "server/discover" && !current:
		return answered(m.ID, nil, invalidParams("server/discover needs %s in _meta", metaVersion))
	case m.Method == "server/discover":
		return answered(m.ID, s.finish(s.discover(), current, true), nil)
	case m.Method == "tools/list":
		return answered(m.ID, s.finish(map[string]any{"tools": s.listTools()}, current, true), nil)
	case m.Method == "tools/call":
		return c.toolCall(m.ID, p, current)
	}
	return answered(m.ID, nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + m.Method})
}

// usesNoHandshake reports whether a request is in the protocol's current form,
// which names its version in every request, or what is wrong with it.
func usesNoHandshake(meta map[string]json.RawMessage) (bool, *rpcError) {
	raw, ok := meta[metaVersion]
	if !ok {
		return false, nil
	}
	var version string
	if json.Unmarshal(raw, &version) != nil {
		return false, invalidParams("%s must be a string", metaVersion)
	}
	if !slices.Contains(versions, version) {
		return false, &rpcError{
			Code: codeUnsupportedVersion, Message: "Unsupported protocol version",
			Data: map[string]any{"supported": versions, "requested": version},
		}
	}
	if version < noHandshake {
		return false, nil
	}
	if caps := bytes.TrimSpace(meta[metaCapabilities]); len(caps) == 0 || caps[0] != '{' {
		return false, invalidParams("missing %s in _meta", metaCapabilities)
	}
	return true, nil
}

func (s *Server) info() map[string]any {
	return map[string]any{"name": s.Name, "version": s.Version}
}

// initialize answers the handshake: in the version asked for when it's one
// that has a handshake, else in the newest that does.
func (s *Server) initialize(version string) map[string]any {
	if !slices.Contains(versions, version) || version >= noHandshake {
		version = latestHandshake
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      s.info(),
		"instructions":    s.Instructions,
	}
}

func (s *Server) discover() map[string]any {
	return map[string]any{
		"supportedVersions": versions,
		"capabilities":      map[string]any{"tools": map[string]any{}},
		"instructions":      s.Instructions,
	}
}

func (s *Server) listTools() []map[string]any {
	tools := make([]map[string]any, len(s.Tools))
	for i, t := range s.Tools {
		tools[i] = map[string]any{
			"name":        t.Name,
			"title":       t.Title,
			"description": t.Description,
			"inputSchema": t.InputSchema,
			"annotations": map[string]any{
				"title":           t.Title,
				"readOnlyHint":    true,
				"destructiveHint": false,
				"idempotentHint":  true,
				"openWorldHint":   false,
			},
		}
	}
	return tools
}

// finish adds to a result what the protocol's current form asks for; keep is
// for one the app may cache.
func (s *Server) finish(result map[string]any, current, keep bool) map[string]any {
	if !current {
		return result
	}
	result["resultType"] = "complete"
	result["_meta"] = map[string]any{metaServerInfo: s.info()}
	if keep {
		result["ttlMs"] = cacheMillis
		result["cacheScope"] = "public"
	}
	return result
}

// toolCall is the answer of a tool, made when its turn comes unless the app
// cancels the request first.
func (c *conn) toolCall(id json.RawMessage, p params, current bool) *pending {
	i := slices.IndexFunc(c.server.Tools, func(t Tool) bool { return t.Name == p.Name })
	if i < 0 {
		return answered(id, nil, invalidParams("Unknown tool: %s", p.Name))
	}
	args := p.Arguments
	if len(args) == 0 || string(args) == "null" {
		args = json.RawMessage("{}")
	}
	key, this := string(id), &call{}
	this.ctx, this.cancel = context.WithCancel(context.Background())
	c.callsMu.Lock()
	c.calls[key] = this
	c.callsMu.Unlock()
	return &pending{tool: true, get: func() *response {
		defer func() {
			c.callsMu.Lock()
			if c.calls[key] == this {
				delete(c.calls, key)
			}
			c.callsMu.Unlock()
			this.cancel()
		}()
		if this.ctx.Err() != nil {
			return nil
		}
		answer := c.server.Tools[i].Call(this.ctx, args)
		if this.ctx.Err() != nil {
			return nil
		}
		return &response{ID: id, Result: c.server.finish(map[string]any{
			"content": []map[string]any{{"type": "text", "text": answer.Text}},
			"isError": answer.Failed,
		}, current, false)}
	}}
}

// write sends v as one line, a *response or a list of them; nothing for a nil
// response.
func (c *conn) write(v any) {
	if r, ok := v.(*response); ok {
		if r == nil {
			return
		}
		r.JSONRPC = "2.0"
	}
	if list, ok := v.([]*response); ok {
		for _, r := range list {
			r.JSONRPC = "2.0"
		}
	}
	var line bytes.Buffer
	enc := json.NewEncoder(&line)
	enc.SetEscapeHTML(false)
	err := enc.Encode(v) // ends the line; JSON holds no other newline
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err == nil {
		_, err = c.out.Write(line.Bytes())
	}
	if err != nil && c.writeErr == nil {
		c.writeErr = err
	}
}
