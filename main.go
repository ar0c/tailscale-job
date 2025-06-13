package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/tidwall/gjson"
	"golang.org/x/oauth2/clientcredentials"
)

func main() {
	os.Setenv("OAUTH_CLIENT_ID", "k1RVNzzDjd11CNTRL")
	os.Setenv("OAUTH_CLIENT_SECRET", "tskey-client-k1RVNzzDjd11CNTRL-BXNji9UAbEBHQ836nGdPEBoeFCWaC2z9d")

	var oauthConfig = &clientcredentials.Config{
		ClientID:     os.Getenv("OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("OAUTH_CLIENT_SECRET"),
		TokenURL:     "https://api.tailscale.com/api/v2/oauth/token",
	}

	client := oauthConfig.Client(context.Background())
	// Replace example.com with your tailnet name.
	resp, err := client.Get("https://api.tailscale.com/api/v2/tailnet/rickleeee98@gmail.com/acl")
	if err != nil {
		log.Fatalf("error getting keys: %v", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("error reading response body: %v", err)
	}

	oldIP := gjson.Get(string(body), "derpMap.Regions.901.Nodes.0.Name")

	resp, err = client.Post("https://api.tailscale.com/api/v2/tailnet/rickleeee98@gmail.com/acl", "application/json",
		strings.NewReader(strings.Replace(string(body), oldIP.String(), "901b", 1)))
	if err != nil {
		log.Fatalf("error getting keys: %v", err)
	}
	fmt.Println(resp)
}
