package opengraph

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/soulteary/sparrow/internal/datatypes"
	"github.com/soulteary/sparrow/internal/define"
	"github.com/soulteary/sparrow/internal/server"
)

func GetOpengraph(imageUrl string, width int, height int, title string, description string, link string, plugin string) (result datatypes.OpenGraph, err error) {
	_, err = url.Parse(link)
	if err != nil {
		return result, err
	}

	result = datatypes.OpenGraph{
		Tags: []datatypes.OpenGraphTag{
			{Type: "og:image", Value: imageUrl},
			{Type: "og:image:width", Value: fmt.Sprintf("%d", width)},
			{Type: "og:image:height", Value: fmt.Sprintf("%d", height)},
			{Type: "og:title", Value: title},
			{Type: "og:description", Value: description},
			{Type: "og:url", Value: link},
			{Type: "og:site_name", Value: plugin},
		},
	}
	return result, nil
}

func OpengraphTag(w http.ResponseWriter, r *http.Request) {
	if !define.ENABLE_PLUGIN {
		server.WriteJSON(w, http.StatusForbidden, "PLIGIN DISABLED")
		return
	}

	target := r.URL.Query().Get("url")
	if target == "" {
		server.WriteJSON(w, http.StatusNotFound, "url is required")
		return
	}

	imageUrl := "https://m.media-amazon.com/images/M/MV5BMjIwNTM0Mzc5MV5BMl5BanBnXkFtZTgwMDk5NDU1ODE@._V1_.jpg"
	width := 1200
	height := 630
	title := "title"
	description := "Card description, some words are omitted here...................."
	url := target
	plugin := "plugin name"

	result, err := GetOpengraph(
		imageUrl, width, height,
		title, description, url,
		plugin,
	)

	if err != nil {
		server.WriteJSON(w, http.StatusBadGateway, err)
		return
	}
	server.WriteJSON(w, http.StatusOK, result)
}
