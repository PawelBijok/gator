package aggregator

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (i *RSSItem) GetDate() (time.Time, error) {
	val, err := time.Parse(time.RFC1123Z, i.PubDate)
	if err != nil {
		return time.Time{}, fmt.Errorf("Could not parse PubDate")
	}
	return val, nil

}

func (f *RSSFeed) PrintTitles() {
	fmt.Printf("%s:\n", f.Channel.Title)
	for _, item := range f.Channel.Item {
		date, err := item.GetDate()
		fmt.Println(item.PubDate)
		if err != nil {
			fmt.Println(err)
		} else {

			fmt.Printf("%s\n", date)
		}
	}
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	httpClient := &http.Client{}
	req.Header.Set("User-Agent", "gator")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var feed RSSFeed
	err = xml.NewDecoder(resp.Body).Decode(&feed)
	html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}
	return &feed, err
}
