package main

import (
	"fmt"
	"net/http"
	"time"

	eb "github.com/soulteary/sparrow/components/event-broker"
	lcs "github.com/soulteary/sparrow/components/local-conversation-storage"
	claude "github.com/soulteary/sparrow/connectors/claude"
	midjourney "github.com/soulteary/sparrow/connectors/mid-journey"
	"github.com/soulteary/sparrow/internal/api"
	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/server"
	"github.com/soulteary/sparrow/internal/version"
)

var brokerPool = eb.NewBrokerManager(256)

func newHandler(pool *eb.BrokersPool) http.Handler {
	mux := http.NewServeMux()
	api.AuthSession(mux)
	api.Public(mux)
	api.Backend(mux, pool)
	return server.Handler(mux)
}

func main() {
	fmt.Printf("Sparrow v%s\n", version.Version)

	lcs.InitStorage(define.LOCAL_CONVERSATION_STORAGE_PATH)

	if define.ENABLE_MIDJOURNEY {
		go func() {
			for {
				if !midjourney.Ready {
					midjourney.KeepConnection(brokerPool, !midjourney.Ready)
				}
				time.Sleep(1 * time.Second)
				fmt.Println("check midjourney")
			}
		}()
	}

	if define.ENABLE_CLAUDE {
		go claude.KeepConnection(brokerPool)
	}

	server.Launched(newHandler(brokerPool))
}
