package main

import (
	"net/http"
	"openai-monitor/feed"
	"time"
)

func main(){
	client := &http.Client{
		Timeout: 10*time.Second,
	}
	monitor := feed.NewFeedMonitor("https://status.openai.com/feed.rss",client,60*time.Second)
	go monitor.Start()
	select{}
}
