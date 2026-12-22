package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type klipyFormat struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type klipyFormatSet struct {
	GIF  klipyFormat `json:"gif"`
	WebP klipyFormat `json:"webp"`
	JPG  klipyFormat `json:"jpg"`
	MP4  klipyFormat `json:"mp4"`
}

type klipyItem struct {
	ID    int64                     `json:"id"`
	Title string                    `json:"title"`
	File  map[string]klipyFormatSet `json:"file"`
}

type klipyResponse struct {
	Result bool `json:"result"`
	Data   struct {
		Data []klipyItem `json:"data"`
	} `json:"data"`
}

type apiGIF struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Tiny        string `json:"tiny"`
	GIF         string `json:"gif"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

func (a *App) klipyKey() string {
	if key := strings.TrimSpace(a.cfg.KlipyAPIKey); key != "" {
		return key
	}
	return strings.TrimSpace(os.Getenv("KLIPY_API_KEY"))
}

func klipyMediaProxy(raw string) string {
	if raw == "" {
		return ""
	}
	return "/api/klipy/media?url=" + url.QueryEscape(raw)
}

func (a *App) handleKlipySearch(w http.ResponseWriter, r *http.Request, me *apiUser) {
	key := a.klipyKey()
	if key == "" {
		jsonErr(w, http.StatusBadRequest, "GIFs are not set up: add klipy_api_key to the server config")
		return
	}
	if !a.searchLimiter.allow(me.ID, 2, 8) {
		jsonErr(w, http.StatusTooManyRequests, "slow down, meow")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	endpoint := "trending"
	params := url.Values{}
	if q != "" {
		endpoint = "search"
		params.Set("q", q)
	}
	params.Set("page", "1")
	params.Set("per_page", "24")
	params.Set("customer_id", strconv.FormatInt(me.ID, 10))
	params.Set("content_filter", "high")
	params.Set("format_filter", "gif,webp")

	apiURL := "https://api.klipy.com/api/v1/" + url.PathEscape(key) + "/gifs/" + endpoint + "?" + params.Encode()
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, apiURL, nil)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not search gifs")
		return
	}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		log.Printf("klipy search: %v", err)
		jsonErr(w, http.StatusBadGateway, "could not reach klipy, meow")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		log.Printf("klipy search: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		jsonErr(w, http.StatusBadGateway, "klipy is not happy right now")
		return
	}
	var payload klipyResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&payload); err != nil {
		jsonErr(w, http.StatusBadGateway, "klipy sent something weird")
		return
	}
	out := make([]apiGIF, 0, len(payload.Data.Data))
	for _, item := range payload.Data.Data {
		thumb := item.File["sm"]
		tiny := thumb.WebP.URL
		if tiny == "" {
			tiny = thumb.JPG.URL
		}
		if tiny == "" {
			tiny = thumb.GIF.URL
		}
		full := item.File["md"].GIF.URL
		if full == "" {
			full = item.File["hd"].GIF.URL
		}
		if full == "" {
			full = tiny
		}
		if tiny == "" || full == "" {
			continue
		}
		width, height := thumb.WebP.Width, thumb.WebP.Height
		if width == 0 {
			width, height = thumb.GIF.Width, thumb.GIF.Height
		}
		out = append(out, apiGIF{
			ID:          strconv.FormatInt(item.ID, 10),
			Description: item.Title,
			Tiny:        klipyMediaProxy(tiny),
			GIF:         klipyMediaProxy(full),
			Width:       width,
			Height:      height,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func klipyHostAllowed(host string) bool {
	switch strings.ToLower(host) {
	case "static.klipy.com", "media.klipy.com", "c.klipy.com":
		return true
	default:
		return false
	}
}

func (a *App) handleKlipyMedia(w http.ResponseWriter, r *http.Request, me *apiUser) {
	raw := r.URL.Query().Get("url")
	target, err := url.Parse(raw)
	if err != nil || target.Scheme != "https" || !klipyHostAllowed(target.Hostname()) {
		http.NotFound(w, r)
		return
	}
	client := &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			if req.URL.Scheme != "https" || !klipyHostAllowed(req.URL.Hostname()) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	req.Header.Set("User-Agent", "adachat/1.0")
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "could not load gif", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.NotFound(w, r)
		return
	}
	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") && !strings.HasPrefix(contentType, "video/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 15<<20))
}
