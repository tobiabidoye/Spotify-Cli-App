package cmd

import("github.com/spf13/cobra")

var rootCmd = &cobra.Command{
	Use: "termify",
	Short: "Terminal spotify application",
	Long: "Command line interface for streaming music from spotify called Termify",
}

func Execute(){
	cobra.CheckErr(rootCmd.Execute())
}

func init(){
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(playCmd)
	rootCmd.AddCommand(pauseCmd)
}
