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

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/model"
	"github.com/evertonbazu/whats4/internal/view"
	"github.com/skip2/go-qrcode"
)

type request struct {
	ID      uint64
	Method  string
	Chat    string
	Text    string
	File    string
	Message string
	Quoted  string
	Emoji   string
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
	CanReply, CanReact             bool
	Quote                          *quote
	Reactions                      []reaction
}

type quote struct {
	Text, FileName  string
	Kind            model.MessageKind
	FromMe, Missing bool
}

type reaction struct {
	Emoji  string
	FromMe bool
}

type messageTarget struct {
	Chat, Message string
}

type searchHit struct {
	ID, Snippet, SenderName string
	At                      time.Time
	FromMe                  bool
}

type messageChange struct {
	Chat    string
	IDs     []string
	Removed bool
}

func displayMessages(ms []model.Message) []message {
	rows := make([]message, 0, len(ms))
	for _, m := range ms {
		rows = append(rows, displayMessage(m))
	}
	return rows
}

func displayMessage(m model.Message) message {
	row := message{
		ID: m.ID, Text: m.Text, SenderName: m.SenderName, FileName: m.FileName,
		FromMe: m.FromMe, Deleted: m.Deleted, ViewOnce: m.ViewOnce,
		At: m.At, AtUnix: m.At.Unix(), AtNanos: m.At.Nanosecond(), Kind: m.Kind,
		Status: m.Status, Cursor: model.CursorOf(m),
		CanReply:  !m.ViewOnce && view.CanReply(m, model.Chat{}, false),
		CanReact:  view.CanReact(m, model.Chat{}, view.SendLockNone),
		Reactions: make([]reaction, 0),
	}
	if m.Deleted || m.Kind == model.KindDeleted {
		return row
	}
	if m.Quote != nil {
		row.Quote = &quote{m.Quote.Text, m.Quote.FileName, m.Quote.Kind, m.Quote.FromMe, m.Quote.Missing}
	} else if m.ReplyToID != "" {
		row.Quote = &quote{Missing: true}
	}
	if m.Reactions != nil {
		for _, r := range m.Reactions.Items {
			row.Reactions = append(row.Reactions, reaction{Emoji: r.Emoji, FromMe: r.FromMe})
		}
	}
	return row
}

func dispatch(ctx context.Context, b model.Backend, q request) (any, error) {
	switch q.Method {
	case "login":
		return nil, b.Login(ctx)
	case "logout":
		return nil, b.Logout(ctx)
	case "chats":
		return b.ListChats(ctx)
	case "search_messages":
		search, ok := b.(model.MessageSearcher)
		if !ok {
			return nil, model.ErrUnsupported
		}
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		matches, err := search.SearchMessages(ctx, model.SearchQuery{ChatID: q.Chat, Term: q.Text})
		if err != nil {
			return nil, err
		}
		hits := make([]searchHit, 0, len(matches))
		for _, hit := range matches {
			text, placeholder := view.SearchResultText(hit)
			if placeholder {
				text = i18n.T(text)
			}
			if hit.ViewOnce {
				text = "Mídia de visualização única"
			}
			hits = append(hits, searchHit{
				ID: hit.ID, Snippet: view.SearchSnippet(text, q.Text, 0),
				SenderName: hit.SenderName, At: hit.At, FromMe: hit.FromMe,
			})
		}
		return hits, nil
	case "message_context":
		window, ok := b.(model.MessageWindower)
		if !ok {
			return nil, model.ErrUnsupported
		}
		ms, _, _, err := window.MessagesAround(ctx, q.Chat, q.Message, model.DefaultWindowRadius)
		if err != nil {
			return nil, err
		}
		return displayMessages(ms), nil
	case "messages":
		ms, err := b.FetchMessages(ctx, q.Chat, 50, q.Before)
		if err != nil {
			return nil, err
		}
		return displayMessages(ms), nil
	case "send":
		if q.Quoted != "" {
			actions, ok := b.(model.MessageActions)
			if !ok {
				return nil, model.ErrUnsupported
			}
			m, err := actions.SendTextWith(ctx, q.Chat, q.Text, model.SendOptions{QuotedID: q.Quoted})
			return displayMessage(m), err
		}
		m, err := b.SendText(ctx, q.Chat, q.Text)
		return displayMessage(m), err
	case "react":
		actions, ok := b.(model.MessageActions)
		if !ok {
			return nil, model.ErrUnsupported
		}
		return nil, actions.React(ctx, q.Chat, q.Message, q.Emoji)
	case "message":
		window, ok := b.(model.MessageWindower)
		if !ok {
			return nil, model.ErrUnsupported
		}
		rows, _, _, err := window.MessagesAround(ctx, q.Chat, q.Message, 1)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.ID == q.Message {
				return displayMessage(row), nil
			}
		}
		return nil, model.ErrNotFound
	case "send_document", "save_media":
		m, ok := b.(model.MediaService)
		if !ok {
			return nil, model.ErrUnsupported
		}
		switch q.Method {
		case "send_document":
			row, err := m.SendMedia(ctx, q.Chat, model.Attachment{Kind: model.KindDocument, Path: q.File}, model.SendOptions{QuotedID: q.Quoted})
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
	case model.EventNewMessage, model.EventMessageUpdate, model.EventMessageStatus, model.EventMessageDeleted, model.EventMessageRemoved:
		change := messageChange{Chat: ev.ChatID, IDs: ev.MessageIDs, Removed: ev.Type == model.EventMessageRemoved}
		if ev.Message != nil {
			change.Chat = ev.Message.ChatID
			if len(change.IDs) == 0 {
				change.IDs = []string{ev.Message.ID}
			}
		}
		return response{Event: "messages", Data: change}
	case model.EventHistorySync:
		return response{Event: "chats"}
	case model.EventReaction:
		if len(ev.MessageIDs) != 0 {
			return response{Event: "reaction", Data: messageTarget{Chat: ev.ChatID, Message: ev.MessageIDs[0]}}
		}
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
	if err := send(response{Event: "ready", Data: 3}); err != nil {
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
