package main

import (
	"anilody/internal/api"
	"anilody/internal/receiver"
	"anilody/internal/config"
	"bufio"
	"fmt"
	"os"
	"sync"
)

func main() {
	userConfig := config.ReadUserConfig("config/Config.txt")
	err := os.MkdirAll(userConfig.OutPath, os.ModePerm)
	if err != nil {
		panic(fmt.Sprintf("Failed Creating Folder %s\n%v", userConfig.OutPath, err))
	}

	aniLodies := api.GetAniLodies(userConfig)

	fmt.Println("Starting Download...")

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, userConfig.ThreadsCount)

	i := 0
	for _, aniLody := range aniLodies {
		wg.Add(1)
		semaphore <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-semaphore }()

			musicName := dependency.FetchAniLody(aniLody, userConfig)
			if musicName != "" {
				fmt.Printf("%d/%d - %s (%s)\n", i+1, len(aniLodies), aniLody.AudioURL, musicName)
			} else {
				fmt.Printf("%d/%d - %s (Already Downloaded)\n", i+1, len(aniLodies), aniLody.AudioURL)
			}
			i++
		}()
	}

	wg.Wait()

	fmt.Println("Finished Download.")

	fmt.Println("\nPress Enter...")
	r := bufio.NewReader(os.Stdin)
	_, _ = r.ReadString('\n')
}
