package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"golang.org/x/oauth2/clientcredentials"
)

func InitRoute(ctx context.Context) {
	g := gin.New()
	g.Routes()
	g.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to the Tailscale IP Sync Service"})
	})
	g.GET("/ts", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Come from /ts"})
	})
	g.POST("/sync-ip", func(c *gin.Context) {
		var request struct {
			NewIP   string `json:"new_ip"`
			Domains string `json:"domains"`
		}

		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request"})
			return
		}

		if request.NewIP == "" {
			c.JSON(400, gin.H{"error": "New IP cannot be empty"})
			return
		}

		SyncIP(request.NewIP)
		SendFeishu(request.Domains, request.NewIP)
		c.JSON(200, gin.H{"message": "IP updated successfully"})
	})
	g.Run(":8080")
	log.Println("Server started on port 8080")
}

func SyncIP(newIP string) {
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

	oldIP := gjson.Get(string(body), "derpMap.Regions.901.Nodes.0.IPV4")

	_, err = client.Post("https://api.tailscale.com/api/v2/tailnet/rickleeee98@gmail.com/acl", "application/json",
		strings.NewReader(strings.Replace(string(body), oldIP.String(), "newIP", 1)))
	if err != nil {
		log.Fatalf("error getting keys: %v", err)
	}
	SendFeishu("ts acl update from "+oldIP.String(), newIP)
}

func SendFeishu(domains, newIP string) {
	bot := "https://open.feishu.cn/open-apis/bot/v2/hook/68d9dbc0-64f3-4b36-a5c6-c50944cf3f6a"
	client := &http.Client{}
	client.Post(bot, "application/json", strings.NewReader(fmt.Sprintf(`
		{"msg_type": "text", "content": {"text": "IP updated successfully for domains: %s to %s"}}
		`, domains, newIP)))
	log.Println("Message sent to Feishu bot")
}
