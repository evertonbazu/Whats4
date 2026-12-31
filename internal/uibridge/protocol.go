// Package uibridge connects the Rust window to the existing Go backend over
// inherited pipes. It does not listen on any address or open account data.
package uibridge

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/evertonbazu/whats4/internal/model"
	"github.com/skip2/go-qrcode"
)

type request struct {
	ID      uint64
	Method  string
	Chat    string
	Text    string
	File    string
	Message string
	Before  *model.Cursor
}

type response struct {
	ID    uint64 `json:"id,omitempty"`
	Event string `json:"event,omitempty"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

type message struct {
	ID, Text, SenderName, FileName string
	FromMe, Deleted, ViewOnce      bool
	At                             time.Time
	AtUnix                         int64
	AtNanos                        int
	Kind                           model.MessageKind
	Status                         model.MessageStatus
	Cursor                         model.Cursor
}

func displayMessage(m model.Message) message {
	return message{
		ID: m.ID, Text: m.Text, SenderName: m.SenderName, FileName: m.FileName,
		FromMe: m.FromMe, Deleted: m.Deleted, ViewOnce: m.ViewOnce,
		At: m.At, AtUnix: m.At.Unix(), AtNanos: m.At.Nanosecond(), Kind: m.Kind,
		Status: m.Status, Cursor: model.CursorOf(m),
	}
}

func dispatch(ctx context.Context, b model.Backend, q request) (any, error) {
	switch q.Method {
	case "login":
		return nil, b.Login(ctx)
	case "logout":
		return nil, b.Logout(ctx)
	case "chats":
		return b.ListChats(ctx)
	case "messages":
		ms, err := b.FetchMessages(ctx, q.Chat, 50, q.Before)
		if err != nil {
			return nil, err
		}
		rows := make([]message, 0, len(ms))
		for _, m := range ms {
			rows = append(rows, displayMessage(m))
		}
		return rows, nil
	case "send":
		m, err := b.SendText(ctx, q.Chat, q.Text)
		return displayMessage(m), err
	case "send_document", "save_media":
		m, ok := b.(model.MediaService)
		if !ok {
			return nil, model.ErrUnsupported
		}
		switch q.Method {
		case "send_document":
			row, err := m.SendMedia(ctx, q.Chat, model.Attachment{Kind: model.KindDocument, Path: q.File}, model.SendOptions{})
			return displayMessage(row), err
		default:
			return nil, m.SaveMediaAs(ctx, q.Chat, q.Message, q.File)
		}
	default:
		return nil, errors.New("comando desconhecido")
	}
}

func project(ev model.Event) response {
	switch ev.Type {
	case model.EventQR:
		png, err := qrcode.Encode(ev.QR, qrcode.Medium, 320)
		if err != nil {
			return response{Event: "status", Data: model.LoginError}
		}
		return response{Event: "qr", Data: png}
	case model.EventStatus:
		return response{Event: "status", Data: ev.Status}
	case model.EventLoggedOut:
		return response{Event: "status", Data: model.LoginLoggedOut}
	case model.EventChatListRefresh, model.EventChatUpdate, model.EventChatMuted:
		return response{Event: "chats"}
	case model.EventNewMessage, model.EventMessageUpdate, model.EventMessageStatus, model.EventMessageDeleted:
		chat := ev.ChatID
		if ev.Message != nil {
			chat = ev.Message.ChatID
		}
		return response{Event: "messages", Data: chat}
	case model.EventHistorySync:
		return response{Event: "chats"}
	}
	return response{}
}

// Serve sends one response per request and forwards the display events needed
// by the Rust window. Closing the input pipe ends the session.
func Serve(ctx context.Context, b model.Backend, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	var writer sync.Mutex
	encoder := json.NewEncoder(out)
	send := func(r response) error {
		writer.Lock()
		defer writer.Unlock()
		return encoder.Encode(r)
	}
	if err := send(response{Event: "ready", Data: 1}); err != nil {
		cancel()
		return err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		events := b.Events()
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-events:
				if !ok {
					cancel()
					return
				}
				if r := project(event); r.Event != "" {
					if send(r) != nil {
						cancel()
						return
					}
				}
			}
		}
	}()
	defer func() { cancel(); <-done }()
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for ctx.Err() == nil && scanner.Scan() {
		var q request
		if err := json.Unmarshal(scanner.Bytes(), &q); err != nil || q.ID == 0 {
			return errors.New("requisição inválida da interface")
		}
		step, end := context.WithTimeout(ctx, 2*time.Minute)
		data, err := dispatch(step, b, q)
		end()
		r := response{ID: q.ID, Data: data}
		if err != nil {
			// Backend errors can contain identifiers and paths. The visible error
			// carries an operation-specific prefix supplied by the window instead.
			r.Data = nil
			r.Error = "A operação não foi concluída. Confira a conexão e tente novamente se necessário."
		}
		if err := send(r); err != nil {
			return fmt.Errorf("responder à interface: %w", err)
		}
	}
	return scanner.Err()
}
