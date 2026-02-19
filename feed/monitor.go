package feed

import (
	"fmt"
	"net/http"
	"time"
	"github.com/mmcdole/gofeed"
)

type FeedMonitor struct {
	URL          string
	Client       *http.Client
	Interval     time.Duration
	Parser       *gofeed.Parser
	SeenEntries  map[string]bool
	ETag         string
	LastModified string
}

func NewFeedMonitor(url string, client *http.Client, interval time.Duration) *FeedMonitor {
	return &FeedMonitor{
		URL:         url,
		Client:      client,
		Interval:    interval,
		Parser:      gofeed.NewParser(),
		SeenEntries: make(map[string]bool),
	}
}

func (f *FeedMonitor) Start() {
	ticker := time.NewTicker(f.Interval)
	defer ticker.Stop()

	for {
		f.checkFeed()
		<-ticker.C
	}
}

func (f *FeedMonitor) checkFeed() {
	req, err := http.NewRequest("GET", f.URL, nil)
	if err != nil {
		fmt.Println("Request error:", err)
		return
	}

	if f.ETag != "" {
		req.Header.Set("If-None-Match", f.ETag)
	}
	if f.LastModified != "" {
		req.Header.Set("If-Modified-Since", f.LastModified)
	}

	resp, err := f.Client.Do(req)
	if err != nil {
		fmt.Println("Fetch error:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return
	}

	f.ETag = resp.Header.Get("ETag")
	f.LastModified = resp.Header.Get("Last-Modified")

	feed, err := f.Parser.Parse(resp.Body)
	if err != nil {
		fmt.Println("Parse error:", err)
		return
	}

	for _, item := range feed.Items {
		if !f.SeenEntries[item.GUID] {
			f.SeenEntries[item.GUID] = true

			fmt.Printf("[%s]\n", item.Published)
			fmt.Printf("Product: %s\n", item.Title)
			fmt.Printf("Status: %s\n", item.Content)
			fmt.Println("--------------------------------------------------")
		}
	}
}
