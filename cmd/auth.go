package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"github.com/spf13/cobra"
	"github.com/toqueteos/webbrowser"
	"golang.org/x/oauth2"
)

var authComplete chan bool = make(chan bool) 
var authUrl string
var spotifyOauthConfig = &oauth2.Config{
	RedirectURL: "http://127.0.0.1:8080/callback",
	ClientID: os.Getenv("SPOTIFY_CLIENT_ID"),
	ClientSecret: os.Getenv("SPOTIFY_CLIENT_SECRET"),
	Scopes: []string {"user-read-playback-state",    // See what's currently playing
    "user-modify-playback-state",  // Play/pause/skip/volume
    "user-read-currently-playing", // Get current track info
    "streaming"},
	Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.spotify.com/authorize", 
	TokenURL:"https://accounts.spotify.com/api/token" },
}

var authCmd = &cobra.Command{
	Use: "auth",
	Short: "Log in to termify",
	Long: "Log in to termify using your spotify login",
	Run: func(cmd * cobra.Command, args[] string){
		oauthSpotifyLogin()
	},
}

func oauthSpotifyLogin(){
	//spotify api redirects to callback url 
	http.HandleFunc("/callback", handleCallback)

    server := &http.Server{Addr: fmt.Sprintf(":8080"),
    	Handler: nil,
    }
	
    log.Printf("server started on port 8080")

    go func(){
        if err := server.ListenAndServe(); err != http.ErrServerClosed {
            log.Printf("%v", err)
        } else {
            log.Println("Server closed!")
        }    
    }()
	authUrl = spotifyOauthConfig.AuthCodeURL("state", oauth2.AccessTypeOffline)    	
	openBrowser(authUrl)
    <-authComplete 	
	log.Println("signal received")
	
	//when channel communicates shutdown 
	ctx, cancel := context.WithTimeout(context.Background(), 5* time.Second)
	defer cancel() 
	if err := server.Shutdown(ctx); err != nil{
		log.Println("server shutdown failed")
	}else{
		log.Println("server shutdown gracefully")
	}

	log.Println("authentication completed successfuly")

}

func openBrowser(url string){
	err := webbrowser.Open(url)
	if err != nil{
		fmt.Println("broswer could not be opened")
	}
}

func handleCallback(w http.ResponseWriter, r * http.Request){	
	//parse url now that its global

	queryParams := r.URL.Query()

	if errorParam := queryParams.Get("error"); errorParam != ""{
		//if an error is present
		log.Println("error in url")
		return
	}

	authorizationCode := queryParams.Get("code")
	if authorizationCode != ""{
		log.Println("authorizationCode" + authorizationCode)
	}else{
		log.Println("authorization code not found")
	}

	ctx := context.Background()
	token,err := spotifyOauthConfig.Exchange(ctx, authorizationCode)
	
	if err != nil{
		log.Printf("Failed to exchange authorization code for token: %v", err)
		http.Error(w, "Failed to get token", http.StatusInternalServerError)
		return
	}
	
	SaveToken(token)
	w.WriteHeader(http.StatusOK)
	w.Write([] byte ("Authentication successful you can close tab"))

	authComplete <- true

}

//function to save oauth2 token as json token in another file
func SaveToken(token * oauth2.Token){
	homeDir, err := os.UserHomeDir()
	if err != nil{
		log.Print("error finding home directory")
	}
	
	configDir := filepath.Join(homeDir,".config", "termify")
	tokenFile := filepath.Join(configDir, "token.json")
	
	//create directory with full permissions if it doesnt exist
	if err := os.MkdirAll(configDir, 0700); err != nil{
		log.Print("failed to create directory")
		return
	}

	file, err := os.Create(tokenFile)

	if err != nil{
		log.Print("file could not be created")
		return
	}

	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")

	if err := encoder.Encode(token); err != nil{
		log.Print("error encoding json")
		return
	}

	log.Println("token saved to file")
}
