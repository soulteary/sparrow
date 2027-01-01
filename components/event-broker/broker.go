package EventBroker

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/soulteary/sparrow/internal/define"
)

type Event struct {
	ConversationID  string
	ParentMessageID string
	Payload         any
}

type EventChan chan Event

type Broker struct {
	ID         int
	Event      EventChan
	Connect    chan EventChan
	Disconnect chan EventChan
	Clients    map[EventChan]struct{}
}

func NewBroker(id int) (broker *Broker) {
	return &Broker{
		ID:         id,
		Event:      make(EventChan, 1),
		Connect:    make(chan EventChan),
		Disconnect: make(chan EventChan),
		Clients:    make(map[EventChan]struct{}),
	}
}

func (broker *Broker) Listen() {
	for {
		select {
		case s := <-broker.Connect:
			broker.Clients[s] = struct{}{}
			log.Println("New Connection, number of client connections:", len(broker.Clients))
		case s := <-broker.Disconnect:
			delete(broker.Clients, s)
			log.Println("Disconnect, number of client connections:", len(broker.Clients))
		case event := <-broker.Event:
			for client := range broker.Clients {
				select {
				case client <- event:
				case <-time.After(define.DEFAULT_EVENT_BROKER_PATIENCE):
					// A client may disconnect while another event is in flight.
					delete(broker.Clients, client)
					close(client)
					log.Println("Ignore client connection.")
				}
			}
		}
	}
}

func (broker *Broker) Serve(w http.ResponseWriter, r *http.Request, messageChan EventChan) {
	conversationID := r.Header.Get("x-conversation-id")
	parentMessageID := r.Header.Get("x-parent-message-id")
	w.Header().Set("Content-Type", "text/event-stream;charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Transfer-Encoding", "chunked")
	select {
	case broker.Connect <- messageChan:
	case <-r.Context().Done():
		return
	}
	defer func() { broker.Disconnect <- messageChan }()
	controller := http.NewResponseController(w)
	for {
		select {
		case <-r.Context().Done():
			return
		case event, ok := <-messageChan:
			if !ok || event.ConversationID != conversationID || event.ParentMessageID != parentMessageID {
				return
			}
			done := IsLastMessage(event.Payload)
			if done {
				defer FreePool(broker.ID)
			}
			if err := writeEvent(w, event.Payload); err != nil {
				return
			}
			if controller.Flush() != nil || done {
				return
			}
		}
	}
}

var escapeEvent = strings.NewReplacer("\r", `\r`, "\n", "\ndata:")

func writeEvent(w io.Writer, payload any) error {
	var data string
	switch v := payload.(type) {
	case string:
		data = v
	case []byte:
		data = string(v)
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			return err
		}
		data = string(encoded)
	}
	_, err := io.WriteString(w, "data:"+escapeEvent.Replace(data)+"\n\n")
	return err
}
