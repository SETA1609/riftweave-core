// Command riftweave is the agent CLI (docs/backend/cli.md): JSON in, JSON out, one call per
// process, no prompts and no colour. It parses, calls core.Run, and formats; it holds no
// rule.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/monsters"
	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/play"
	"github.com/SETA1609/riftweave-core/backend/contract"
	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/mcp"
)

// Exit codes (docs/backend/cli.md#errors-and-exit-codes).
const (
	exitOK      = 0
	exitRule    = 1
	exitInput   = 2
	exitRuleset = 3
)

// The agent CLI's subcommands (docs/backend/cli.md), as its arguments name them.
const (
	subcommandHelp       = "help"
	subcommandList       = "list"
	subcommandDescribe   = "describe"
	subcommandSettings   = "settings"
	subcommandExport     = "export"
	subcommandImport     = "import"
	subcommandCharacters = "characters"
	subcommandMonster    = "monster"
	subcommandPlay       = "play"
	subcommandMCP        = "mcp"
)

// Its flags, and the file argument that reads the input from stdin.
const (
	flagData          = "--data"
	flagDev           = "--dev"
	flagHelp          = "--help"
	flagHelpShort     = "-h"
	flagEnableModules = "--enable-modules"
	flagAcceptLoss    = "--accept-loss"
	flagName          = "--name"
	flagAs            = "--as"
	flagKeep          = "--keep"
	flagPrefix        = "--"
	stdinArgument     = "-"
)

// The words after `characters`, `characters party`, and `profile`.
const (
	characterList      = "list"
	characterShow      = "show"
	characterExport    = "export"
	characterDuplicate = "duplicate"
	characterDelete    = "delete"
	characterImport    = "import"
	characterParty     = "party"
	partyAdd           = "add"
	partyExport        = "export"
	profileSelect      = "select"
	profileCurrent     = "current"
	profileUnselect    = "unselect"
)

const usage = `usage: riftweave [--data <dir>] <command> [file]
       riftweave --dev dev [<operation>] [file]
       riftweave list
       riftweave describe <command>
       riftweave [--dev] play
       riftweave [--dev] mcp
       riftweave settings export [file] | import <file>
       riftweave export <character|session|spell|monster> [file]
       riftweave import <file> [--enable-modules | --accept-loss]
       riftweave characters <list | show | export | import | duplicate | delete | party> ...
       riftweave monster <new | edit | show | list | export | import> ...

A command reads one JSON object from the file, or from stdin, and writes its result to
stdout. Errors are JSON on stderr. Exit 0 ok, 1 rule error, 2 bad input, 3 no ruleset.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv))
}

// fail writes one JSON error line on stderr and returns the exit code.
func fail(stderr io.Writer, code int, format string, args ...any) int {
	body, _ := json.Marshal(map[string]string{"error": fmt.Sprintf(format, args...)})
	fmt.Fprintf(stderr, "%s\n", body)
	return code
}

// run is the whole CLI, with its process boundaries as arguments so a test can drive it.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	var dataFlag string
	var devFlag bool
	for len(args) > 0 {
		if strings.HasPrefix(args[0], "--data=") {
			dataFlag, args = strings.TrimPrefix(args[0], "--data="), args[1:]
		} else if len(args) > 1 && args[0] == flagData {
			dataFlag, args = args[1], args[2:]
		} else if args[0] == flagDev {
			devFlag, args = true, args[1:]
		} else {
			break
		}
	}
	if len(args) == 0 {
		return fail(stderr, exitInput, "no command; run `riftweave help`")
	}
	switch args[0] {
	case subcommandHelp, flagHelpShort, flagHelp:
		fmt.Fprint(stdout, usage)
		return exitOK
	case subcommandList:
		return list(stdout, stderr)
	case subcommandDescribe:
		if len(args) != 2 {
			return fail(stderr, exitInput, "describe takes one command")
		}
		content, err := fs.ReadFile(contract.Files, args[1]+".json")
		if err != nil || !slices.Contains(core.Commands(), args[1]) {
			return fail(stderr, exitInput, "unknown command %q", args[1])
		}
		_, _ = stdout.Write(content)
		return exitOK
	case subcommandSettings:
		return settingsCommand(args[1:], stdout, stderr, getenv)
	case subcommandExport:
		return exportCommand(args[1:], dataFlag, stdin, stdout, stderr, getenv)
	case subcommandImport:
		return importCommand(args[1:], dataFlag, stdout, stderr, getenv)
	case subcommandMonster:
		return monsterCommand(args[1:], dataFlag, stdin, stdout, stderr, getenv)
	case subcommandCharacters:
		return charactersEntry(args[1:], dataFlag, stdout, stderr, getenv)
	case subcommandPlay:
		return interactive(dataFlag, devFlag, stdin, stdout, stderr, getenv)
	case subcommandMCP:
		return serveMCP(dataFlag, devFlag, stdin, stdout, stderr, getenv)
	}
	return command(args, dataFlag, devFlag, stdin, stdout, stderr, getenv)
}

// devOperations are the names `riftweave dev <operation>` takes (docs/backend/dev-mode.md).
var devOperations = []string{string(core.DevResource), string(core.DevXP), string(core.DevLevel), string(core.DevAttribute), string(core.DevSkill),
	string(core.DevCondition), string(core.DevEffect), string(core.DevItem), string(core.DevTurns)}

// withDevOperation puts the operation named on the command line into the JSON input.
func withDevOperation(input []byte, operation string) ([]byte, error) {
	var fields map[string]any
	if err := json.Unmarshal(input, &fields); err != nil {
		return nil, err
	}
	fields["operation"] = operation
	return json.Marshal(fields)
}

// isTerminal reports whether the file is a character device, so play never waits on a pipe.
func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// interactive runs the human CLI (docs/backend/cli.md#human-mode).
func interactive(dataFlag string, devFlag bool, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	if file, isFile := stdin.(*os.File); !isFile || !isTerminal(file) {
		return fail(stderr, exitInput, "play needs a terminal; agents call a command directly")
	}
	directory, err := rulesetDirectory(dataFlag, getenv)
	if err != nil {
		return fail(stderr, exitRuleset, "%v", err)
	}
	opened, err := core.Open(directory)
	if err != nil {
		return fail(stderr, exitRuleset, "loading %s: %v", directory, err)
	}
	if devFlag {
		opened.EnableDev()
	}
	options, err := playOptions(directory, getenv)
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	options.Dev = devFlag
	options.Import = playImport(checkerFor(opened.Run, directory), directory, options.Settings)
	if library, err := libraryFor(checkerFor(opened.Run, directory), directory, options.Settings, getenv); err == nil {
		options.Characters = &library
	}
	var model play.Model = play.NewWith(opened.Run, options)
	var program *tea.Program = tea.NewProgram(model, tea.WithInput(stdin), tea.WithOutput(stdout))
	if _, err := program.Run(); err != nil {
		return fail(stderr, exitInput, "play needs a terminal: %v", err)
	}
	return exitOK
}

// serveMCP runs the MCP server on stdio until stdin ends (docs/backend/mcp.md).
func serveMCP(dataFlag string, devFlag bool, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	directory, err := rulesetDirectory(dataFlag, getenv)
	if err != nil {
		return fail(stderr, exitRuleset, "%v", err)
	}
	opened, err := core.Open(directory)
	if err != nil {
		return fail(stderr, exitRuleset, "loading %s: %v", directory, err)
	}
	if devFlag {
		opened.EnableDev()
	}
	server, err := mcp.New(opened.Run, filepath.Join(directory, "..", "schemas", "schema.json"), devFlag)
	if err != nil {
		return fail(stderr, exitRuleset, "building the tools: %v", err)
	}
	// The profile tools need this device's character list; without a settings directory there are none.
	if settingsFile, err := settingsPath(getenv); err == nil {
		if file, err := savedSettings(settingsFile); err == nil {
			if library, err := libraryFor(checkerFor(opened.Run, directory), directory, file, getenv); err == nil {
				server.UseProfiles(profileStore{library})
			}
		}
		// The monster tools need this device's monster list (BE_S20_03).
		if library, err := monsterLibraryFor(opened, directory, getenv); err == nil {
			server.UseMonsters(monsters.Tools{Library: library})
		}
	}
	if err := server.Serve(stdin, stdout); err != nil {
		return fail(stderr, exitInput, "mcp: %v", err)
	}
	return exitOK
}

// list prints every command with the summary from its contract file.
func list(stdout, stderr io.Writer) int {
	type entry struct {
		Name    string `json:"name"`
		Summary string `json:"summary"`
	}
	var entries []entry = []entry{}
	for _, name := range core.Commands() {
		var file struct{ Summary string }
		content, err := fs.ReadFile(contract.Files, name+".json")
		if err == nil {
			err = json.Unmarshal(content, &file)
		}
		if err != nil {
			return fail(stderr, exitRuleset, "contract for %s: %v", name, err)
		}
		entries = append(entries, entry{Name: name, Summary: file.Summary})
	}
	body, _ := json.Marshal(entries)
	fmt.Fprintf(stdout, "%s\n", body)
	return exitOK
}

// command runs one core command on the input from a file or stdin.
func command(args []string, dataFlag string, devFlag bool, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	var name string = args[0]
	if !slices.Contains(core.Commands(), name) {
		return fail(stderr, exitInput, "unknown command %q", name)
	}
	var devOperation string
	if core.Command(name) == core.CommandDev && len(args) > 1 && slices.Contains(devOperations, args[1]) {
		devOperation, args = args[1], append([]string{name}, args[2:]...)
	}
	if len(args) > 2 {
		return fail(stderr, exitInput, "%s takes at most one input file", name)
	}
	var input []byte
	var err error
	if len(args) == 2 && args[1] != stdinArgument {
		input, err = os.ReadFile(args[1])
	} else {
		input, err = io.ReadAll(stdin)
	}
	if err != nil {
		return fail(stderr, exitInput, "reading the input: %v", err)
	}
	if devOperation != "" {
		if input, err = withDevOperation(input, devOperation); err != nil {
			return fail(stderr, exitInput, "reading the input: %v", err)
		}
	}
	if core.Command(name) == core.CommandSession {
		if input, err = withProfileStart(input, dataFlag, getenv); err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
	}
	directory, err := rulesetDirectory(dataFlag, getenv)
	if err != nil {
		return fail(stderr, exitRuleset, "%v", err)
	}
	opened, err := core.Open(directory)
	if err != nil {
		return fail(stderr, exitRuleset, "loading %s: %v", directory, err)
	}
	if devFlag {
		opened.EnableDev()
	}
	output, err := opened.Run(name, input)
	switch {
	case err == nil:
		fmt.Fprintf(stdout, "%s\n", output)
		return exitOK
	case errors.Is(err, core.ErrRule):
		fmt.Fprintf(stderr, "%s\n", output)
		return exitRule
	default:
		return fail(stderr, exitInput, "%v", err)
	}
}

// rulesetDirectory is the --data flag, else RIFTWEAVE_DATA, else the first ruleset/data from
// the current directory upward.
func rulesetDirectory(dataFlag string, getenv func(string) string) (string, error) {
	if dataFlag != "" {
		return dataFlag, nil
	}
	if fromEnvironment := getenv("RIFTWEAVE_DATA"); fromEnvironment != "" {
		return fromEnvironment, nil
	}
	directory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		var candidate string = filepath.Join(directory, "ruleset", "data")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
		var parent string = filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("no ruleset/data found; pass --data <dir> or set RIFTWEAVE_DATA")
		}
		directory = parent
	}
}
