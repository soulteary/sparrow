module github.com/soulteary/sparrow

go 1.27.5

require (
	github.com/google/uuid v1.6.0
	github.com/gorilla/websocket v1.5.1
	github.com/sashabaranov/go-openai v1.44.0
)

replace github.com/gorilla/websocket => ./pkg/gorilla/websocket
