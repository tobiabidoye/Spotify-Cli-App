package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
	"github.com/zmb3/spotify/v2"
	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)


var playCmd = &cobra.Command{
	Use: "play",
	Short: "command to start spotify locally and play specific song",
	Run: func(cmd * cobra.Command, args [] string){
		if len(args) != 2{
			fmt.Println("enter a good songname and artist")
			return
		}

		ctx := context.Background()

		var token oauth2.Token
		err := readToken(&token)

		if err != nil{
			log.Println("error fetching token")
			return
		}
		
		token,err = refreshToken(token, ctx)

		if err != nil{
			fmt.Println("error refreshing token")
			return
		}
		//create a new spotify client	
		err = searchTrack(token, ctx, args)	

		if err != nil{
			fmt.Print(err)
			return
		}
		
	},
}


func readToken(token * oauth2.Token) error{
	homeDir, err := os.UserHomeDir()

	if err != nil{
		return fmt.Errorf("error finding user home directory")	
	}

	tokenFile := filepath.Join(homeDir, ".config", "termify", "token.json")
	
	data, err := os.ReadFile(tokenFile)

	if err != nil{
		return fmt.Errorf("error reading token file. Try authenticating again")	
	}
	

	if err := json.Unmarshal(data, &token); err != nil{
		return fmt.Errorf("error decoding json")	
	}

	return nil
}
//function to refresh tokens
func refreshToken(token oauth2.Token, ctx context.Context) (oauth2.Token, error){
		
		if token.Expiry.Before(time.Now()){
			log.Println("token expired refreshing...")
			ts := spotifyOauthConfig.TokenSource(ctx, &token)
			newToken, err := ts.Token()
			if err != nil{	
				return oauth2.Token{}, fmt.Errorf("error with refreshing token %v", err)
			}

			token = *newToken
			SaveToken(&token)
		}
		
		return token, nil 
}

//function which displays track we searched for
func searchTrack(token oauth2.Token, ctx context.Context, args [] string)error{

		httpClient := spotifyOauthConfig.Client(ctx, &token)
		client := spotify.New(httpClient)		
		
		songName := args[0] 
		artist := args[1]

		query := fmt.Sprintf("track:%s artist:%s", songName, artist)

		result, err := client.Search(ctx, query, spotify.SearchTypeTrack)

		if err != nil{	
			return fmt.Errorf("search failed")
		}
		
		log.Println("searching for song:", query)

		if result.Tracks != nil{
			log.Println("tracks")
			
			for _, track := range result.Tracks.Tracks{
				
				for _, artist := range track.Artists{
					fmt.Println("track ", track.Name, " by " , artist.Name, " Album ", track.Album.Name)
				}

				
			}
		}else{
			//if the song is not founf	
			return fmt.Errorf("song not found")
		}
			
		var mytrack spotify.URI	
		if result.Tracks != nil && len(result.Tracks.Tracks) > 0{	
			mytrack = result.Tracks.Tracks[0].URI
		}else{
			return fmt.Errorf("track not found :(")	
		}

		playOpt := &spotify.PlayOptions{
			URIs: []spotify.URI{mytrack},
		}

		err = client.PlayOpt(ctx,playOpt)
			
		if err != nil{
			log.Println("ensure you have an active device")
			return fmt.Errorf("failed to play track %v ", err)
		}

		return nil
}
