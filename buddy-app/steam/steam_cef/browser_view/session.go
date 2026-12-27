package browserview

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync/atomic"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	runtimeEnableMethod        = "Runtime.enable"
	runtimeAddBindingMethod    = "Runtime.addBinding"
	runtimeEvaluateMethod      = "Runtime.evaluate"
	runtimeBindingCalledMethod = "Runtime.bindingCalled"
	pageEnableMethod           = "Page.enable"
	pageAddScriptMethod        = "Page.addScriptToEvaluateOnNewDocument"
	inputDispatchKeyMethod     = "Input.dispatchKeyEvent"

	unusedKey               = "F24"
	unusedKeyVirtualKeyCode = 0x87

	postMessageBinding = "__sidb_post_message"

	readLimitBytes = 15 * 1024 * 1024
)

type session struct {
	ws            *websocket.Conn
	lastRequestID atomic.Int64
}

type command struct {
	ID     int64          `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params,omitempty"`
}

type debuggerMessage struct {
	Method string `json:"method"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
	Params struct {
		Name    string `json:"name"`
		Payload string `json:"payload"`
	} `json:"params"`
	Result struct {
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	} `json:"result"`
}

func dial(ctx context.Context, webSocketDebuggerURL string) (*session, error) {
	ws, _, err := websocket.Dial(ctx, webSocketDebuggerURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDebuggerUnreachable, err)
	}
	ws.SetReadLimit(readLimitBytes)
	return &session{
		ws: ws,
	}, nil
}

func (s *session) close() {
	_ = s.ws.CloseNow()
}

func (s *session) send(ctx context.Context, method string, params map[string]any) error {
	return wsjson.Write(ctx, s.ws, command{
		ID:     s.lastRequestID.Add(1),
		Method: method,
		Params: params,
	})
}

func (s *session) addPostMessageBinding(ctx context.Context) error {
	err := s.send(ctx, runtimeEnableMethod, nil)
	if err != nil {
		return err
	}
	return s.send(ctx, runtimeAddBindingMethod, map[string]any{
		"name": postMessageBinding,
	})
}

func (s *session) evaluateOnNewDocument(ctx context.Context, js string) error {
	err := s.send(ctx, pageEnableMethod, nil)
	if err != nil {
		return err
	}
	return s.send(ctx, pageAddScriptMethod, map[string]any{
		"source": js,
	})
}

func (s *session) evaluate(ctx context.Context, js string) error {
	return s.send(ctx, runtimeEvaluateMethod, map[string]any{
		"expression":  js,
		"userGesture": true,
	})
}

// After a mouse press, Chromium withholds :focus-visible from script focus until the next key event.
func (s *session) restoreFocusVisible(ctx context.Context) error {
	for _, keyEventType := range []string{"rawKeyDown", "keyUp"} {
		err := s.send(ctx, inputDispatchKeyMethod, map[string]any{
			"type":                  keyEventType,
			"key":                   unusedKey,
			"code":                  unusedKey,
			"windowsVirtualKeyCode": unusedKeyVirtualKeyCode,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *session) forwardPostedMessages(ctx context.Context, receiver *session, receiveFunction string) error {
	for {
		var msg debuggerMessage
		err := wsjson.Read(ctx, s.ws, &msg)
		if err != nil {
			return err
		}
		if msg.Error != nil {
			slog.Error("Steam browser view command refused", "error", msg.Error.Message)
			continue
		}
		if msg.Result.ExceptionDetails != nil {
			slog.Error("Steam browser view JS failed", "exception", string(msg.Result.ExceptionDetails))
			continue
		}
		if msg.Method != runtimeBindingCalledMethod || msg.Params.Name != postMessageBinding {
			continue
		}

		var posted browserViewMessage
		err = json.Unmarshal([]byte(msg.Params.Payload), &posted)
		if err != nil || !posted.allowed() {
			slog.Warn("Dropped Steam browser view message", "message", posted.Message, "error", err)
			continue
		}
		payload, err := json.Marshal(posted)
		if err != nil {
			return err
		}
		err = receiver.evaluate(ctx, fmt.Sprintf("%s?.(%s)", receiveFunction, payload))
		if err != nil {
			return err
		}
		if receiveFunction == receiveFromParent {
			err = receiver.restoreFocusVisible(ctx)
			if err != nil {
				return err
			}
		}
	}
}
