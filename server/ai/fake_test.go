package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// fakeModel replays scripted responses and records every request.
type fakeModel struct {
	script   []Response
	err      error
	requests []Request
}

func (f *fakeModel) Complete(_ context.Context, req Request) (Response, error) {
	f.requests = append(f.requests, req)
	if f.err != nil {
		return Response{}, f.err
	}
	if len(f.requests) > len(f.script) {
		return Response{}, errors.New("fake model: script ran out")
	}
	return f.script[len(f.requests)-1], nil
}

// call builds a response with one tool call whose input is v as JSON.
func call(name string, v any) Response {
	in, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return Response{ToolCalls: []ToolCall{{ID: fmt.Sprintf("call-%s", name), Name: name, Input: in}}}
}
