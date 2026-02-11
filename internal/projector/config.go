package projector

import (
	"fmt"
	"projector/internal/opts"
)

type Operation int

const (
	Print Operation = iota
	Add
	Remove
	Exec
)

type ProjectorCfg struct {
	Pwd        string
	ConfigPath string
	Operation  Operation
	Arguments  []string
}

func (o Operation) String() string {
	switch o {
	case Print:
		return "print"
	case Add:
		return "add"
	case Remove:
		return "remove"
	case Exec:
		return "exec"
	default:
		return "unknown"
	}
}

func getOperation(args []string) (Operation, error) {
	if len(args) < 1 {
		return -1, fmt.Errorf("missing operation")
	}

	op := args[0]
	switch op {
	case "p", "print":
		return Print, nil

	case "a", "add":
		return Add, nil

	case "r", "rm", "remove":
		return Remove, nil

	case "e", "exec":
		return Exec, nil
	}

	return -1, fmt.Errorf("unknown operation: %#v", op)
}

func getArguments(args []string) []string {
	if len(args) < 2 {
		return []string{}
	}

	return args[1:]
}

func NewProjectorCfg(opts *opts.ProjectorOpts) (*ProjectorCfg, error) {
	op, err := getOperation(opts.Arguments)
	if err != nil {
		return nil, fmt.Errorf("failed to get operation: %v", err)
	}

	return &ProjectorCfg{
		Operation:  op,
		Arguments:  getArguments(opts.Arguments),
		Pwd:        opts.Pwd,
		ConfigPath: opts.ConfigPath,
	}, nil
}
