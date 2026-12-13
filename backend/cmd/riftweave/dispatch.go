package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/contract"
	"github.com/SETA1609/riftweave-core/backend/core"
)

// cliCall is what a subcommand reads: its arguments after the global flags, and the process
// boundaries.
type cliCall struct {
	args     []string
	dataFlag string
	devFlag  bool
	stdin    io.Reader
	stdout   io.Writer
	stderr   io.Writer
	getenv   func(string) string
}

// subcommands answers each subcommand name with its handler (docs/backend/cli.md). Adding one is one row.
var subcommands = map[string]func(cliCall) int{
	subcommandHelp:       helpCommand,
	flagHelpShort:        helpCommand,
	flagHelp:             helpCommand,
	subcommandList:       listCommand,
	subcommandDescribe:   describeCommand,
	subcommandSettings:   settingsEntry,
	subcommandExport:     exportEntry,
	subcommandImport:     importEntry,
	subcommandMonster:    monsterEntry,
	subcommandCharacters: charactersEntryCall,
	subcommandPlay:       playCommand,
	subcommandMCP:        mcpCommand,
}

func helpCommand(call cliCall) int {
	fmt.Fprint(call.stdout, usage)
	return exitOK
}

func listCommand(call cliCall) int {
	return list(call.stdout, call.stderr)
}

// describeCommand writes the contract of one command.
func describeCommand(call cliCall) int {
	if len(call.args) != 2 {
		return fail(call.stderr, exitInput, "describe takes one command")
	}
	content, err := fs.ReadFile(contract.Files, call.args[1]+".json")
	if err != nil || !slices.Contains(core.Commands(), call.args[1]) {
		return fail(call.stderr, exitInput, "unknown command %q", call.args[1])
	}
	_, _ = call.stdout.Write(content)
	return exitOK
}

func settingsEntry(call cliCall) int {
	return settingsCommand(call.args[1:], call.stdout, call.stderr, call.getenv)
}

func exportEntry(call cliCall) int {
	return exportCommand(call.args[1:], call.dataFlag, call.stdin, call.stdout, call.stderr, call.getenv)
}

func importEntry(call cliCall) int {
	return importCommand(call.args[1:], call.dataFlag, call.stdout, call.stderr, call.getenv)
}

func monsterEntry(call cliCall) int {
	return monsterCommand(call.args[1:], call.dataFlag, call.stdin, call.stdout, call.stderr, call.getenv)
}

func charactersEntryCall(call cliCall) int {
	return charactersEntry(call.args[1:], call.dataFlag, call.stdout, call.stderr, call.getenv)
}

func playCommand(call cliCall) int {
	return interactive(call.dataFlag, call.devFlag, call.stdin, call.stdout, call.stderr, call.getenv)
}

func mcpCommand(call cliCall) int {
	return serveMCP(call.dataFlag, call.devFlag, call.stdin, call.stdout, call.stderr, call.getenv)
}

// commandAnswer writes a core command's answer: the result on stdout, a rule error's answer on
// stderr with the rule exit code, and any other error as bad input.
func commandAnswer(output []byte, err error, stdout, stderr io.Writer) int {
	if err == nil {
		fmt.Fprintf(stdout, "%s\n", output)
		return exitOK
	}
	if errors.Is(err, core.ErrRule) {
		fmt.Fprintf(stderr, "%s\n", output)
		return exitRule
	}
	return fail(stderr, exitInput, "%v", err)
}

// dataFlagValue reads a leading --data flag, either --data=<dir> or --data <dir>. It reports
// false when the first argument is not one.
func dataFlagValue(args []string) (string, []string, bool) {
	if value, found := strings.CutPrefix(args[0], flagDataPrefix); found {
		return value, args[1:], true
	}
	if len(args) > 1 && args[0] == flagData {
		return args[1], args[2:], true
	}
	return "", args, false
}
