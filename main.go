package main

import (
	"fmt"
	"golangNinja/platform"
	"log"
	"time"
)

func main() {
	coincapClient, err := platform.NewClient(time.Second * 10)
	if err != nil {
		log.Fatal(err)
	}
	asset, err := coincapClient.GetAssets()
	if err != nil {
		log.Fatal(err)
	}
	for _, asset := range asset {
		fmt.Println(asset)
	}
}
