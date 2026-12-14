package federation

import (
	"context"
	"fmt"
	"sync"
)

// BaselineExecutor runs in-process baseline DSL tools (echo, fetch, parse, store, get_data).
type BaselineExecutor struct {
	mu       sync.Mutex
	handlers map[string]func(context.Context, map[string]any) (map[string]any, error)
	kv       map[string]any
}

// NewBaselineBuiltins registers in-process implementations for baseline static DSL tools.
func NewBaselineBuiltins() *BaselineExecutor {
	e := &BaselineExecutor{
		handlers: map[string]func(context.Context, map[string]any) (map[string]any, error){},
		kv:       map[string]any{},
	}
	e.handlers["echo"] = func(_ context.Context, args map[string]any) (map[string]any, error) {
		return map[string]any{"echo": args}, nil
	}
	e.handlers["fetch"] = func(_ context.Context, args map[string]any) (map[string]any, error) {
		url, _ := args["url"].(string)
		if url == "" {
			return nil, fmt.Errorf("fetch: url is required")
		}
		return map[string]any{"url": url, "content": "fetched:" + url}, nil
	}
	e.handlers["parse"] = func(_ context.Context, args map[string]any) (map[string]any, error) {
		body, _ := args["body"].(string)
		if body == "" {
			return nil, fmt.Errorf("parse: body is required")
		}
		format, _ := args["format"].(string)
		return map[string]any{"format": format, "parsed": body}, nil
	}
	e.handlers["store"] = func(_ context.Context, args map[string]any) (map[string]any, error) {
		key, _ := args["key"].(string)
		if key == "" {
			return nil, fmt.Errorf("store: key is required")
		}
		e.mu.Lock()
		e.kv[key] = args["value"]
		e.mu.Unlock()
		return map[string]any{"stored": true, "key": key}, nil
	}
	e.handlers["get_data"] = func(_ context.Context, args map[string]any) (map[string]any, error) {
		key, _ := args["key"].(string)
		if key == "" {
			return nil, fmt.Errorf("get_data: key is required")
		}
		e.mu.Lock()
		value := e.kv[key]
		e.mu.Unlock()
		return map[string]any{"key": key, "value": value}, nil
	}
	return e
}

// Execute runs a registered baseline tool by name.
func (e *BaselineExecutor) Execute(ctx context.Context, name string, args map[string]any) (map[string]any, error) {
	fn, ok := e.handlers[name]
	if !ok {
		return nil, fmt.Errorf("unknown builtin: %s", name)
	}
	return fn(ctx, args)
}
