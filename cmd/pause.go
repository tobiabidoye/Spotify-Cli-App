package cmd

import (
	"context"
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/zmb3/spotify/v2"
	"golang.org/x/oauth2"
)


var pauseCmd = &cobra.Command{
	Use: "pause",
	Short: "command to pause music",
	Run: func(cmd * cobra.Command, args [] string){
		var token oauth2.Token
		ctx := context.Background()
		err := readToken(&token)

		if err != nil{
			log.Println(err)	
			return 
		}

		token,err = refreshToken(token, ctx)

		if err != nil{
			log.Println(err)		
			return
		}
		
		
		httpClient := spotifyOauthConfig.Client(ctx, &token)
		client := spotify.New(httpClient)		
		err = client.Pause(ctx)

		if err != nil{
			log.Println("song could not be paused: ", err)	
		}

		fmt.Println("song paused")		
	},
}
