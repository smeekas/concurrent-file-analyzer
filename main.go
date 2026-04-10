package main

import (
	"fmt"
	"os"
	"smeekas/analyzer/core"
	"sync"

	"github.com/spf13/cobra"
)

var rootCmd = cobra.Command{
	Use:   "da",
	Short: "disk analyzer",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Please provide path")
			return
		}
		path := args[0]
		var wg sync.WaitGroup
		wg.Add(1)
		core.Worker_pool(path, &wg)
		// res := core.Analyze(path, &wg)
		wg.Wait()
		// fmt.Println(float64(res.Size) / 1000.0 / 1000.0)

	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
