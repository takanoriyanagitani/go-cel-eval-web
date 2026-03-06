package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/ext"
	ce "github.com/takanoriyanagitani/go-cel-eval-web/cel/eval"
	"syscall/js"
)

//nolint:gochecknoglobals
var jsGlobal js.Value = js.Global()

func releaseAll(funcs ...js.Func) {
	for _, f := range funcs {
		f.Release()
	}
}

type Result struct {
	Output map[string]any `json:"output"`
	Error  string         `json:"error"`
}

func (r Result) ToJSON() ([]byte, error) { return json.Marshal(r) }

func (r Result) ToJSONString() (string, error) {
	jdat, err := r.ToJSON()
	if nil != err {
		return "", err
	}

	return string(jdat), nil
}

type Env struct{ ce.Eval }

func (e Env) ProcessTask(_this js.Value, args []js.Value) any {
	if 2 != len(args) {
		return `{"output":null, "error": "invalid arguments"}`
	}

	var vcel js.Value = args[0]
	var vctx js.Value = args[1]

	if js.TypeString != vcel.Type() {
		return `{"output":null, "error": "invalid cel expr"}`
	}

	if js.TypeString != vctx.Type() {
		return `{"output":null, "error": "invalid context string"}`
	}

	var cel string = vcel.String()
	var scx string = vctx.String()

	out, err := e.Eval.ToRaw()(
		context.Background(),
		cel,
		scx,
	)

	if nil != err {
		var emsg string = fmt.Sprintf(
			"cel: %s, context: %s, emsg: %s",
			cel,
			scx,
			err.Error(),
		)
		return fmt.Sprintf(
			`{"output":null, "error": "%s"}`,
			emsg,
		)
	}

	var omap map[string]any
	err = json.Unmarshal([]byte(out), &omap)

	if nil != err {
		return `{"output":null, "error": "invalid output json"}`
	}

	result := Result{
		Output: omap,
		Error:  "",
	}

	jstr, err := result.ToJSONString()

	if nil != err {
		return `{"output":null, "error": "invalid output result"}`
	}

	return jstr
}

func sub(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var opts []cel.EnvOption = []cel.EnvOption{
		ext.Strings(),
		ext.Math(),
		ext.Lists(),
		ext.Sets(),
		ext.Encoders(),
		ext.TwoVarComprehensions(),
		cel.Variable(
			"input",
			cel.MapType(
				cel.StringType,
				cel.AnyType,
			),
		),
	}

	cfg := ce.Config{Options: opts}
	cenv, err := cfg.ToEnv()
	if nil != err {
		panic(err)
	}

	var eval ce.Eval = cenv.ToEval()
	env := Env{Eval: eval}

	var processTask func(js.Value, []js.Value) any = env.ProcessTask

	var ptask js.Func = js.FuncOf(processTask)
	jsGlobal.Set(
		"processTask",
		ptask,
	)

	var shutdown js.Func = js.FuncOf(func(
		_this js.Value,
		_args []js.Value,
	) any {
		fmt.Println("shutting down...")
		cancel()
		return nil
	})
	jsGlobal.Set("shutdown", shutdown)

	<-ctx.Done()

	releaseAll(
		ptask,
		shutdown,
	)
}

func main() {
	sub(context.Background())
}
