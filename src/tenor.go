package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type tenorMedia struct {
	URL  string `json:"url"`
	Dims []int  `json:"dims"`
}

type tenorResult struct {
	ID                 string                `json:"id"`
	ContentDescription string                `json:"content_description"`
	MediaFormats       map[string]tenorMedia `json:"media_formats"`
}

type tenorResponse struct {
	Results []tenorResult `json:"results"`
}

type apiGIF struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Tiny        string `json:"tiny"`
	GIF         string `json:"gif"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

func (a *App) tenorKey() string {
	if key := strings.TrimSpace(a.cfg.TenorAPIKey); key != "" {
		return key
	}
	return strings.TrimSpace(os.Getenv("TENOR_API_KEY"))
}

func tenorMediaProxy(raw string) string {
	if raw == "" {
		return ""
	}
	return "/api/tenor/media?url=" + url.QueryEscape(raw)
}

func (a *App) handleTenorSearch(w http.ResponseWriter, r *http.Request, me *apiUser) {
	key := a.tenorKey()
	if key == "" {
		jsonErr(w, http.StatusBadRequest, "GIFs are not set up: add tenor_api_key to the server config")
		return
	}
	if !a.searchLimiter.allow(me.ID, 2, 8) {
		jsonErr(w, http.StatusTooManyRequests, "slow down, meow")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	endpoint := "featured"
	params := url.Values{}
	if q != "" {
		endpoint = "search"
		params.Set("q", q)
	}
	params.Set("key", key)
	params.Set("limit", "24")
	params.Set("media_filter", "tinygif,gif")
	params.Set("contentfilter", "high")

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://tenor.googleapis.com/v2/"+endpoint+"?"+params.Encode(), nil)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not search gifs")
		return
	}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		log.Printf("tenor search: %v", err)
		jsonErr(w, http.StatusBadGateway, "could not reach tenor, meow")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		log.Printf("tenor search: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		jsonErr(w, http.StatusBadGateway, "tenor is not happy right now")
		return
	}
	var payload tenorResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		jsonErr(w, http.StatusBadGateway, "tenor sent something weird")
		return
	}
	out := make([]apiGIF, 0, len(payload.Results))
	for _, result := range payload.Results {
		tiny := result.MediaFormats["tinygif"]
		full := result.MediaFormats["gif"]
		if tiny.URL == "" {
			tiny = full
		}
		if full.URL == "" {
			full = tiny
		}
		if tiny.URL == "" {
			continue
		}
		width, height := 0, 0
		if len(tiny.Dims) == 2 {
			width, height = tiny.Dims[0], tiny.Dims[1]
		}
		out = append(out, apiGIF{
			ID:          result.ID,
			Description: result.ContentDescription,
			Tiny:        tenorMediaProxy(tiny.URL),
			GIF:         tenorMediaProxy(full.URL),
			Width:       width,
			Height:      height,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func tenorHostAllowed(host string) bool {
	switch strings.ToLower(host) {
	case "media.tenor.com", "c.tenor.com", "media1.tenor.com":
		return true
	default:
		return false
	}
}

func (a *App) handleTenorMedia(w http.ResponseWriter, r *http.Request, me *apiUser) {
	raw := r.URL.Query().Get("url")
	target, err := url.Parse(raw)
	if err != nil || target.Scheme != "https" || !tenorHostAllowed(target.Hostname()) {
		http.NotFound(w, r)
		return
	}
	client := &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			if req.URL.Scheme != "https" || !tenorHostAllowed(req.URL.Hostname()) {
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
