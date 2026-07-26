package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type   assetsResponce struct {
	Data       []assetData `json:"data"`
	Timestamp  int64      `json:"timestamp"`
}

type  assetData struct {
	ID				string  `json:"id"`
	Rank      string   `json:"rank"`
	Symbol		string    `json:"symbol"`
	Name			string		`json:"name"`
	Sypply    string			`json:"sypply"`
	MaxSyply	string			`json:"maxSyply"`
	MarketCapUSD  string    `json:"marketCapUsd"`
	VolumeUSD24h   string  `json:"volumeUsd24Hr"`	
	PriceUSD			string   `json:"priceUsd"`

}

func (d assetData)Info() string {
	return fmt.Sprintf("[ID] %s | [RANK] %s | [SYMBOL] %s | [NAME] %s |  [PRICE]  %s ",
	d.ID, d.Rank , d.Symbol , d.Name , d.PriceUSD)	
}


type loggingRoundTripper struct {func (l loggingRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	fmt.Fprintf(l.logger, "[%s] %s %s\n", time.Now().Format(time.ANSIC), r.Method, r.URL)
	return l.next.RoundTrip(r)
}
	logger io.Writer
	next   http.RoundTripper
}

func (l loggingRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	fmt.Fprintf(l.logger, "[%s] %s %s\n", time.Now().Format(time.ANSIC), r.Method, r.URL)
	return l.next.RoundTrip(r)
}

func main() {
	client := http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 0 && via[len(via)-1].Response != nil {
				fmt.Println(via[len(via)-1].Response.Status)
			}func (l loggingRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	fmt.Fprintf(l.logger, "[%s] %s %s\n", time.Now().Format(time.ANSIC), r.Method, r.URL)
	return l.next.RoundTrip(r)
}
			fmt.Println("REDIRECT")
			return nil
		},
		Transport: loggingRoundTripper{
			logger: os.Stdout,
			next:   http.DefaultTransport,
		},
	}

	resp, err := client.Get("http://example.com")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	fmt.Println("Response status", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	var  r  assetsResponce
	if err  = json.Unmarshal(body, &r); err != nil {
		log.Fatal(err)
	}
	for _, asset := range r.Data {
		fmt.Println(asset.Info())
	}
}
