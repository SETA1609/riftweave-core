// Package mcp serves the commands as Model Context Protocol tools on stdio (docs/backend/mcp.md):
// JSON-RPC 2.0, one message per line. Like every adapter it parses, calls the core, and
// formats; it holds no rule. The tools are generated from backend/contract/ at start-up.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"sync"

	"github.com/SETA1609/riftweave-core/backend/contract"
	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// Runner runs one command on JSON input, as core.Core.Run does.
type Runner func(name string, input []byte) ([]byte, error)

// protocolVersions are the MCP versions the server speaks, newest first.
var protocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// JSON-RPC error codes.
const (
	parseError     = -32700
	methodNotFound = -32601
	invalidParams  = -32602
)

const defsPrefix = "#/$defs/"

// Tool is one entry of tools/list.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Server is one MCP session over a core: the tools, the game session it holds, and the device's
// profile when it has one. tools is every function the server runs (search finds among them, and a
// plan calls them); listed is what tools/list answers, search and execute only (BE_S32_10). mu
// serializes the calls a plan makes, since they share the held session.
type Server struct {
	run      Runner
	dev      bool
	tools    []Tool
	listed   []Tool
	mu       sync.Mutex
	session  json.RawMessage
	profiles Profiles
	monsters Monsters
}

// Monsters is a GM's own monster list (BE_S20_03, docs/backend/files.md#the-monster-list). Each
// returns the JSON the tool returns.
type Monsters interface {
	New(key, from string, templates []string, overrides map[string]json.RawMessage) (json.RawMessage, error)
	Options(from string) (json.RawMessage, error)
	Save(monster json.RawMessage) (json.RawMessage, error)
	List() (json.RawMessage, error)
	Export(key string) (json.RawMessage, error)
	Import(file json.RawMessage) (json.RawMessage, error)
}

// The monster tools, served only with a monster list.
const (
	toolMonsterNew     = "monster_new"
	toolMonsterOptions = "monster_options"
	toolMonsterSave    = "monster_save"
	toolMonsterList    = "monster_list"
	toolMonsterExport  = "monster_export"
	toolMonsterImport  = "monster_import"
)

// MonsterTools are the tools UseMonsters adds.
var MonsterTools = []string{toolMonsterNew, toolMonsterOptions, toolMonsterSave, toolMonsterList, toolMonsterExport, toolMonsterImport}

// UseMonsters serves the monster tools over this list.
func (server *Server) UseMonsters(monsters Monsters) {
	server.monsters = monsters
	var key = map[string]any{"type": "string", "pattern": "^[a-z][a-z0-9_]*$"}
	server.tools = append(server.tools,
		Tool{toolMonsterNew, "Start a GM's own monster from a creature type, a core monster, or a saved custom monster (from: custom:monster/<key>), take templates (slot=key, one per slot) and overrides (fields of the row), save it under key, and show its stat block and where each field came from (overridden, templated, or inherited).", object(map[string]any{"key": key, "from": map[string]any{"type": "string"}, "templates": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "overrides": map[string]any{"type": "object"}}, "key", "from")},
		Tool{toolMonsterOptions, "What a custom monster may choose on a base (from): the template slots still open with the templates that fit each, the slots the base fills already, and the fields an override may change.", object(map[string]any{"from": map[string]any{"type": "string"}}, "from")},
		Tool{toolMonsterSave, "Check a monster row (key, base, overrides) and save it, replacing the one with its key; the result is the row, composed, and its stat block as monster_sheet gives it. A row with problems is refused with them and not saved. No player limit applies.", object(map[string]any{"monster": map[string]any{"type": "object"}}, "monster")},
		Tool{toolMonsterList, "The GM's monsters: key, label, level, and role; one that no longer checks with its problem.", object(map[string]any{})},
		Tool{toolMonsterExport, "A saved monster as a monster file (docs/backend/files.md).", object(map[string]any{"key": key}, "key")},
		Tool{toolMonsterImport, "Read a monster file and save its monster, replacing the one with its key.", object(map[string]any{"file": map[string]any{"type": "object"}}, "file")},
	)
}

// Profiles is a device's profile, the current character of a single player (BE_S25_04,
// docs/backend/files.md#the-profile). Each returns the JSON the tool returns.
type Profiles interface {
	Get() (json.RawMessage, error)
	Select(id string) (json.RawMessage, error)
	Clear() (json.RawMessage, error)
	Actor() (json.RawMessage, error) // the profile's stored actor, for a session_start with no start
}

// The profile tools, served only with a profile store.
const (
	toolProfileGet    = "profile_get"
	toolProfileSelect = "profile_select"
	toolProfileClear  = "profile_clear"
	toolSessionStart  = "session_start"
	toolSessionLoad   = "session_load"
	toolSessionSave   = "session_save"
	toolSessionStep   = "session_step"
	toolSessionReplay = "session_replay"
	toolSessionDev    = "session_dev"
	toolSearch        = "search"
)

// The MCP methods the server answers.
const (
	methodInitialize = "initialize"
	methodPing       = "ping"
	methodToolsList  = "tools/list"
	methodToolsCall  = "tools/call"
)

// JSON's null.
const jsonNull = "null"

// ProfileTools are the tools UseProfiles adds.
var ProfileTools = []string{toolProfileGet, toolProfileSelect, toolProfileClear}

// UseProfiles serves the profile tools over this store, and lets session_start leave out its
// start to begin from the profile's character.
func (server *Server) UseProfiles(profiles Profiles) {
	server.profiles = profiles
	for index, tool := range server.tools {
		if tool.Name == toolSessionStart {
			delete(tool.InputSchema, "required")
			tool.Description = "Start a session from a stored actor and hold it; with no start, from the profile's character."
			server.tools[index] = tool
		}
	}
	server.tools = append(server.tools,
		Tool{toolProfileGet, "The profile: the current character's id and when it was selected, with its sync fields; null when none is selected.", object(map[string]any{})},
		Tool{toolProfileSelect, "Make the saved character with this id the profile.", object(map[string]any{"character_id": map[string]any{"type": "string"}}, "character_id")},
		Tool{toolProfileClear, "Clear the profile; play then asks which character.", object(map[string]any{})},
	)
}

// New builds the tools from the contract and the ruleset's schema.json at schemaPath.
func New(run Runner, schemaPath string, dev bool) (*Server, error) {
	shared, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil, err
	}
	pool, err := registry.DefinitionPool(shared)
	if err != nil {
		return nil, err
	}
	var server *Server = &Server{run: run, dev: dev}
	for _, name := range core.Commands() {
		if core.Command(name) == core.CommandDev && !dev {
			continue
		}
		content, err := fs.ReadFile(contract.Files, name+".json")
		if err != nil {
			return nil, fmt.Errorf("contract for %s: %w", name, err)
		}
		entry, err := registry.ReadEntry(name, content, pool)
		if err != nil {
			return nil, fmt.Errorf("contract for %s: %w", name, err)
		}
		server.tools = append(server.tools, Tool{Name: name, Description: entry.Summary + " The rules are in " + entry.Docs + ".", InputSchema: entry.InputSchema})
	}
	for _, session := range sessionTools(dev) {
		schema, err := registry.Standalone(session.InputSchema, pool, nil)
		if err != nil {
			return nil, fmt.Errorf("%s input: %w", session.Name, err)
		}
		session.InputSchema = schema
		server.tools = append(server.tools, session)
	}
	server.listed = listedTools(server.tools)
	return server, nil
}

// The descriptions of the two listed tools: they teach the loop (search, read the schema, then
// execute a plan). Each listed entry, its schema included, stays under 1024 bytes.
const (
	searchDescription  = "Find the functions this server runs. pattern is a regular expression matched against each function's name, summary, and input fields (e.g. \"arena|profile\"); detail is names or full (full adds each input schema). Match a function first, then read its schema (detail full), then call it through `execute`."
	executeDescription = "Run a plan: {\"steps\":[{\"id\",\"call\",\"input\",\"needs\"}],\"return\":[ids]}. A {\"$ref\":\"id.result.path\"} in an input passes one step's result to another. Three steps: a=f; b=g needs a, input {\"$ref\":\"a.result.x\"}; c=h needs b; return c."
)

// listedTools are the tools tools/list answers: search, then execute, with the loop's descriptions.
func listedTools(tools []Tool) []Tool {
	var listed []Tool
	for _, name := range []string{toolSearch, toolExecute} {
		for _, tool := range tools {
			if tool.Name == name {
				tool.Description = map[string]string{toolSearch: searchDescription, toolExecute: executeDescription}[name]
				listed = append(listed, tool)
				break
			}
		}
	}
	return listed
}

func object(properties map[string]any, required ...string) map[string]any {
	var schema map[string]any = map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func reference(name string) map[string]any { return map[string]any{"$ref": defsPrefix + name} }

// sessionTools hold one game session between calls (docs/backend/mcp.md#tools).
func sessionTools(dev bool) []Tool {
	var tools = append(arenaToolList(), []Tool{
		{toolSessionStart, "Start a session from a stored actor and hold it.", object(map[string]any{"start": reference("stored_actor")}, "start")},
		{toolSessionStep, "Run one step of the held session; returns the command's result and the actor after it.", object(map[string]any{"step": reference("session_step")}, "step")},
		{toolSessionSave, "The held session, as the session command returns it, to save as JSON.", object(map[string]any{})},
		{toolSessionLoad, "Hold a saved session.", object(map[string]any{"session": reference("session")}, "session")},
		{toolSessionReplay, "Rebuild the held session from its start and log; matches says whether it equals the saved actor.", object(map[string]any{})},
	}...)
	if dev {
		tools = append(tools, Tool{toolSessionDev, "Run one dev operation on the held session (docs/backend/dev-mode.md); returns the actor after it.",
			map[string]any{"type": "object", "properties": map[string]any{"operation": map[string]any{"type": "string"}}, "required": []string{"operation"}}})
	}
	return tools
}

// Serve answers each line of `in` on `out` until `in` ends.
func (server *Server) Serve(in io.Reader, out io.Writer) error {
	var reader *bufio.Reader = bufio.NewReader(in)
	for {
		line, err := reader.ReadBytes('\n')
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			if answer := server.Handle(trimmed); answer != nil {
				if _, writeError := fmt.Fprintf(out, "%s\n", answer); writeError != nil {
					return writeError
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

func answer(id json.RawMessage, result any) []byte {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	return body
}

func failure(id json.RawMessage, code int, message string) []byte {
	if id == nil {
		id = json.RawMessage("null")
	}
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}})
	return body
}

// Handle answers one JSON-RPC message; a notification gets nil.
func (server *Server) Handle(line []byte) []byte {
	var message request
	if err := json.Unmarshal(line, &message); err != nil {
		return failure(nil, parseError, "not JSON: "+err.Error())
	}
	if message.ID == nil {
		return nil // a notification, such as notifications/initialized
	}
	switch message.Method {
	case methodInitialize:
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(message.Params, &params)
		var version string = protocolVersions[0]
		if slices.Contains(protocolVersions, params.ProtocolVersion) {
			version = params.ProtocolVersion
		}
		return answer(message.ID, map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "riftweave", "version": "0"},
		})
	case methodPing:
		return answer(message.ID, map[string]any{})
	case methodToolsList:
		return answer(message.ID, map[string]any{"tools": server.listed})
	case methodToolsCall:
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(message.Params, &params); err != nil {
			return failure(message.ID, invalidParams, err.Error())
		}
		if len(params.Arguments) == 0 || string(params.Arguments) == jsonNull {
			params.Arguments = json.RawMessage("{}")
		}
		var arguments map[string]json.RawMessage
		if err := json.Unmarshal(params.Arguments, &arguments); err != nil {
			return failure(message.ID, invalidParams, "arguments must be a JSON object")
		}
		if !slices.ContainsFunc(server.listed, func(tool Tool) bool { return tool.Name == params.Name }) {
			return failure(message.ID, invalidParams, unknownTool(params.Name))
		}
		output, err := server.callSafely(params.Name, params.Arguments, arguments)
		return answer(message.ID, toolResult(output, err))
	}
	return failure(message.ID, methodNotFound, fmt.Sprintf("method %q is not served", message.Method))
}

// toolResult is the JSON as text and as structuredContent; any error is an error result.
func toolResult(output []byte, err error) map[string]any {
	if err != nil && !errors.Is(err, core.ErrRule) {
		output, _ = json.Marshal(map[string]string{"error": err.Error()})
	}
	var structured any
	_ = json.Unmarshal(output, &structured)
	return map[string]any{
		"content":           []any{map[string]any{"type": "text", "text": string(output)}},
		"structuredContent": structured,
		"isError":           err != nil,
	}
}

// callSafely runs call, and a panic in the tool comes back as the error the call answers with, so
// one bad call never ends the server (BE_S08_43).
func (server *Server) callSafely(name string, raw json.RawMessage, arguments map[string]json.RawMessage) (output []byte, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			output, err = nil, fmt.Errorf("%s failed: %v", name, recovered)
		}
	}()
	return server.call(name, raw, arguments)
}

var errNoSession = errors.New("no session is held; call session_start or session_load first")

// call runs one tool: a command on its arguments, or a session tool on the held session.
func (server *Server) call(name string, raw json.RawMessage, arguments map[string]json.RawMessage) ([]byte, error) {
	switch name {
	case toolSearch:
		return server.search(raw)
	case toolExecute:
		return server.execute(raw)
	case toolProfileGet:
		return server.profiles.Get()
	case toolProfileSelect:
		var id string
		_ = json.Unmarshal(arguments["character_id"], &id)
		return server.profiles.Select(id)
	case toolProfileClear:
		return server.profiles.Clear()
	case toolMonsterNew:
		var key, from string
		var templates []string
		var overrides map[string]json.RawMessage
		_ = json.Unmarshal(arguments["key"], &key)
		_ = json.Unmarshal(arguments["from"], &from)
		_ = json.Unmarshal(arguments["templates"], &templates)
		_ = json.Unmarshal(arguments["overrides"], &overrides)
		return server.monsters.New(key, from, templates, overrides)
	case toolMonsterOptions:
		var from string
		_ = json.Unmarshal(arguments["from"], &from)
		return server.monsters.Options(from)
	case toolMonsterSave:
		return server.monsters.Save(arguments["monster"])
	case toolMonsterList:
		return server.monsters.List()
	case toolMonsterExport:
		var key string
		_ = json.Unmarshal(arguments["key"], &key)
		return server.monsters.Export(key)
	case toolMonsterImport:
		return server.monsters.Import(arguments["file"])
	case toolSessionStart:
		var start json.RawMessage = arguments["start"]
		if start == nil && server.profiles != nil {
			actor, err := server.profiles.Actor()
			if err != nil {
				return nil, err
			}
			start = actor
		}
		output, err := server.run("session", jsonObject("operation", "start", "start", start))
		if err != nil {
			return output, err
		}
		return server.hold(output)
	case toolSessionLoad:
		server.session = append(json.RawMessage(nil), arguments["session"]...)
		return server.session, nil
	case toolSessionSave:
		if server.session == nil {
			return nil, errNoSession
		}
		return server.session, nil
	case toolArenaStart, toolArenaMenu, toolArenaAct, toolArenaEndTurn, toolArenaState, toolArenaAudit:
		return server.callArena(name, arguments)
	case toolSessionStep, toolSessionReplay, toolSessionDev:
		if server.session == nil {
			return nil, errNoSession
		}
	default:
		return server.run(name, raw)
	}
	var output []byte
	var err error
	switch name {
	case toolSessionStep:
		output, err = server.run("session", jsonObject("operation", "step", "session", server.session, "step", arguments["step"]))
	case toolSessionReplay:
		output, err = server.run("session", jsonObject("operation", "replay", "session", server.session))
	case toolSessionDev:
		var fields map[string]json.RawMessage = map[string]json.RawMessage{}
		for key, value := range arguments {
			fields[key] = value
		}
		fields["session"] = server.session
		body, _ := json.Marshal(fields)
		output, err = server.run("dev", body)
	}
	if err != nil {
		return output, err
	}
	var result struct {
		Session json.RawMessage `json:"session"`
		Result  json.RawMessage `json:"result"`
		Matches *bool           `json:"matches"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}
	server.session = result.Session
	if name == toolSessionReplay {
		return output, nil
	}
	var actor struct {
		Actor json.RawMessage `json:"actor"`
	}
	_ = json.Unmarshal(result.Session, &actor)
	var reply map[string]json.RawMessage = map[string]json.RawMessage{"actor": actor.Actor}
	if name == toolSessionStep {
		reply["result"] = result.Result
		if result.Result == nil {
			reply["result"] = json.RawMessage("null")
		}
	}
	return json.Marshal(reply)
}

// hold keeps the session a session command returned, and returns it.
func (server *Server) hold(output []byte) ([]byte, error) {
	var result struct {
		Session json.RawMessage `json:"session"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}
	server.session = result.Session
	return server.session, nil
}

// jsonObject builds a JSON object from key, value pairs; a value may be raw JSON.
func jsonObject(pairs ...any) []byte {
	var fields map[string]any = make(map[string]any, len(pairs)/2)
	for index := 0; index+1 < len(pairs); index += 2 {
		fields[pairs[index].(string)] = pairs[index+1]
	}
	body, _ := json.Marshal(fields)
	return body
}
