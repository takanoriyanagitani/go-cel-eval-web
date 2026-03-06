package eval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types/ref"
)

var (
	ErrInvalidOutput    error = errors.New("invalid output")
	ErrInvalidInputJSON error = errors.New("invalid input json")
)

type Cel = string

type Input = map[string]any
type Output = map[string]any

type Eval func(context.Context, Cel, Input) (Output, error)

type EvalRaw func(ctx context.Context, cel string, input string) (string, error)

func (e Eval) ToRaw() EvalRaw {
	return func(
		ctx context.Context,
		cel string,
		inputJson string,
	) (outputJson string, err error) {
		var imap map[string]any
		err = json.Unmarshal([]byte(inputJson), &imap)
		if nil != err {
			return "", fmt.Errorf(
				"%w(%s): %w",
				ErrInvalidInputJSON,
				inputJson,
				err,
			)
		}

		out, err := e(ctx, cel, imap)
		if nil != err {
			return "", err
		}

		dat, err := json.Marshal(out)
		if nil != err {
			return "", err
		}

		return string(dat), nil
	}
}

type Environment struct{ *cel.Env }

type Ast struct{ *cel.Ast }

func (e Environment) Compile(cel Cel) (Ast, error) {
	ast, issues := e.Env.Compile(cel)
	if nil == issues {
		return Ast{ast}, nil
	}

	var err error = issues.Err()
	if nil != err {
		return Ast{}, err
	}

	return Ast{ast}, nil
}

type Program struct{ cel.Program }

func (e Environment) Instantiatate(ast Ast) (Program, error) {
	prog, err := e.Env.Program(ast.Ast)
	return Program{Program: prog}, err
}

type Val struct{ ref.Val }

func (v Val) ToMapAny() (any, error) {
	return v.Val.ConvertToNative(reflect.TypeFor[map[string]any]())
}

func (v Val) ToOutput() (Output, error) {
	many, err := v.ToMapAny()
	if nil != err {
		return nil, err
	}

	switch m := many.(type) {
	case map[string]any:
		return m, nil
	default:
		return nil, ErrInvalidOutput
	}
}

func (p Program) Evaluate(ctx context.Context, input Input) (Output, error) {
	val, _, err := p.Program.ContextEval(ctx, input)
	if nil != err {
		return nil, err
	}
	return Val{val}.ToOutput()
}

func (e Environment) ToEval() Eval {
	return func(
		ctx context.Context,
		cel Cel,
		inp Input,
	) (Output, error) {
		ast, err := e.Compile(cel)
		if nil != err {
			return nil, err
		}

		prog, err := e.Instantiatate(ast)
		if nil != err {
			return nil, err
		}

		return prog.Evaluate(ctx, inp)
	}
}

type Config struct{ Options []cel.EnvOption }

func (c Config) ToEnv() (Environment, error) {
	env, err := cel.NewEnv(c.Options...)
	return Environment{env}, err
}
